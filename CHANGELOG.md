# Changelog

All notable changes to this project are documented in this file. Entries are
grouped by release and version numbers use semantic versioning.

## [Unreleased]

## [0.4.0] - 2026-12-27

Reconciles the SDK with the current v1 API: social accounts on LinkedIn,
Instagram, WhatsApp, Telegram and Facebook, the Premium pool warmup tier, the
domain and mailbox store with Cloudflare DNS connections, CompanyEnrich
research, campaign step reordering and linked step appends, bulk campaign
and lead actions, team management over API keys, the GraphKit workspace
connection, managed placement tests, campaign lead review, agencies, client reports, tool migrations, the
Partnership mailbox connect API, the lead finder, inbox placement, CRM mode
with Salesforce, Apollo and Clay, mailbox and contact imports, the reauth
family, sender allocation and provider rules on campaigns, guarded writes,
quoted replies, email and agent sign-in, and the newer realtime events. Four
changes are breaking.

### Changed

- **Breaking:** `AssistantService.Approve` takes the `toolCallID` it answers
  (`PendingTool.ToolCallID`, or `AgentEvent.ToolCallID` on the approval event).
  The server requires it, so every approval without it failed with a 400. A
  call the session no longer waits on reports `ErrCodeApprovalNotPending`.
- `PoolLinkStartParams` carries `RemoteOrganizationID`, which the server
  requires to open a link.
- Stopping a campaign takes `PermSendCampaigns` or `PermWriteCampaigns`.
  Changing `CampaignUpdateParams.Status` to anything but paused or draft also
  needs `PermSendCampaigns`.
- `EmailService.List` also takes `PermReadUnibox`, which fills only each
  mailbox's identity, signature and tags.
- The inbox agent sends by itself only under `Organization.InboxReplyRules`;
  the godoc no longer says it never does.
- Contact bulk calls are documented with their 10,000-id limit.
- `ColdRamp.DaysToFullCap` is -1 when no date is known.
- `LoginParams.ReferralCode` is deprecated: current servers do not read it.
- Gateway: the package documentation covers what an API key limited to some
  mailboxes receives.

- `BillingService.SetPremiumPool` takes a `*PremiumPoolSetParams` (`Size` and
  `ExpectedChargeCents`) instead of a bare size, because choosing or leaving
  Unlimited now has to confirm the charge the buyer was shown. The Premium
  pool sells 250 slots and Unlimited (`PremiumPoolUnlimited`); `Block` and
  `BlockCents` are kept for older clients only.
- `EmailService.CompleteGraphKitVendorLink` takes a
  `*VendorLinkCompleteParams`, which adds `MailboxLinkAccount` for a
  per-account link.
- Mailbox sources now take an API key or OAuth token, not only a session,
  and the godoc names each method's scope: mailbox imports, domain-wide
  grants, sending domains and inbox vendors (`PermReadEmails` to read,
  `PermWriteEmails` to change, `PermConnectEmails` to hand over a
  credential), and `EmailService.Signin` (`PermReadEmails`). Only
  `StartMicrosoftGrant`, `FinishMicrosoftGrant`, `StartGraphKitVendorLink`,
  `StartGraphKitVendorAccount` and `DownloadImportFailures` stay
  session-only. A key or token with `PermConnectEmails` may send
  `SharedPassword` on a vendor import.
- Members, roles, invitations and member access on `OrganizationService` take
  an API key with `PermReadTeam` or `PermManageTeam`; the godoc says so.
- The mailbox connect routes (`ConnectMailbox*`, sign-in links) are
  documented as open to every plan. `partnership_plan_required` now only
  refuses saving a workspace's own mailbox OAuth app. `PermConnectEmails` may
  be granted to a third-party OAuth app; `PermAppGrantable` leaves out
  `PermManageTeam` instead.
- `PermReadOnly` adds `PermReadTeam`, and `PermFullAccess` adds
  `PermManageTeam` and `PermGraphKit`, matching the server's presets.
- `OutreachService.Update` is documented as merging into the stored settings:
  blocks and fields the SDK does not model keep their values, and an unknown
  field name answers 400.
- `StoreConnectManual` is deprecated: a new manual connect answers 422
  `ErrCodeConnectMethodUnavailable`. Domains already connected that way keep
  working. `RemoveDomain` also refuses a domain with subdomains.
- Automatic reload: `AutoReloadParams.AmountUSD` is the least a reload adds,
  at least $10 when enabled, and may be at or below the threshold.
- `AgencyRef.CanLeave` is always true on current servers, and
  `OrganizationService.LeaveAgency` lets an owner who also owns the agency
  leave.
- Inbox vendors: `EmailService.ListVendors`, `VendorMailboxes` and
  `ImportVendorMailboxes`, and mailbox imports' `ListImports` and
  `ImportRows`, are documented as taking an API key or OAuth token with
  `PermWriteEmails`, not only a session. A key limited to some mailboxes is
  refused with `ErrCodeAPIKeyMailboxLimited`, and an import from a key or
  token may not carry `SharedPassword`
  (`ErrCodeMailboxVendorImportCredentialRequiresSession`).
- `MailboxImportRow.Fields` is documented as nil for an API key or OAuth
  token; only a dashboard session receives a row's uploaded fields.
- `gateway.TaskProgressEvent.Status` is documented with the
  `gateway.TaskStatus*` constants, which include `TaskStatusDeferred` (a send
  held back before it left; nothing was sent).
- `ContactVerificationOverview.Provider` is documented as an open set that
  includes `cleanmylist` and `mailveri`.

- `ErrCodeEmptyStepBody` is documented as also covering a social message,
  InMail, comment or voice note step with nothing to send.
- `Email.WarmupPoolType` is documented with the Premium pool: a Regular pool
  mailbox holding a Premium pool slot warms in the Premium pool, which
  `Email.WarmupTier` reports.

- `CreditSettings`, `CreditUsage` (with its points and buckets) and
  `CreditTransaction` also decode the server's `*_usd` dollar fields. Before,
  only the legacy credit integers were read, so most of the settings response
  was dropped.
- The `EmailService.Delete` and `BulkDelete` godoc names the
  `purchased_mailbox` and `partner_managed_mailbox` refusals.
- `ErrCodePaymentMethodRequired` is documented as a 402 on store orders as
  well as the 409 from a balance top-up.

- **Breaking:** the one-time campaign kind is gone. `Campaign.Kind`,
  `CampaignCreateParams.Kind`, `CampaignListParams.Kind`,
  `CampaignsOverview.OneTime` and the `CampaignKindSequence` and
  `CampaignKindOneTime` constants are removed, because the server no longer
  sends or reads them.
- **Breaking:** `AuthService.ChangePassword` now returns
  `(*Session, *Response, error)`. A password change ends every session and the
  server answers with the token pair of a replacement session. Use
  `ChangePasswordWith` to also set `RevokeAPICredentials`.
- **Breaking (value):** the OAuth app status the server sends is `"disabled"`.
  `OAuthAppDisabled` is added and `OAuthAppInactive` is a deprecated alias
  with the same `"disabled"` value.
- Gateway: API keys and OAuth access tokens are sent in the
  `X-Warmbly-Token` handshake header, and only a short-lived connection JWT
  goes in the query string. A refused handshake's `{code, reason}` body is
  decoded into a `*JoinError`.
- `AnalyticsService.Accounts` follows the cursor until the inventory is
  exhausted; `AccountsPage` reads one page.
- `WarmupHealth.SpamScore` is documented as always 0 and deprecated.

- `PermFullAccess` now includes the new workspace scopes `PermConnectEmails`,
  `PermManageReports` and `PermImportTools`, matching the server's full access
  preset. `PermAppGrantable` also leaves out `PermConnectEmails`, which a
  third-party app can never be granted.
- `FormService.ListSubmissions` pages by the server's opaque cursor
  (`FormSubmissionListParams.Cursor`). `Page.NextCursor` is no longer an
  RFC 3339 timestamp; `Before` still works against older servers.
- `Invitation.Expired` also reports true when the server marks the
  invitation expired (`Invitation.Lapsed`).
- Notification preference updates are merged over the stored preferences by
  the server, so categories the SDK does not know are left alone.

### Fixed

- `WarmupDomainPlacement.Domain` was always empty, because the server groups by
  provider and sends `label`. `Label` carries it and `Domain` is deprecated.
- Fields the server returned but the SDK dropped: `Sender`, `Hold` and `CC` on
  `ContactCampaignProgress`; `Paused` and `Providers` on `CampaignLeadCounts`;
  `Contact.MailHost`, `Outreach` and `VerificationRequestedAt`;
  `ContactEngagement.ReadsOn`; the verifier fields on
  `ContactVerificationDetail` and `ContactVerificationResult`;
  `OutreachSettings.InboxTagging` and `ExternalWarmup`; the approval card on
  `PendingTool` and `AgentEvent`; `ABAnalysis.Steps`; `OpenTrackedSent` and
  `ClickTrackedSent` on the analytics totals; `Automated`, `AutomatedUnread`
  and `Drafts` on `UniboxOverview`; `Subscription.Managed` and its details;
  `AuthConfig.Brand`, `APIURL` and `GmailOAuthConnect`;
  `Organization.Timezone` and `Category`; `Role.ActsInScope`; form triage;
  `LeadSyncSource.SegmentIDs`; `LeadConfig.WebReader` and `WebSearch`;
  `CreditContext`'s names and ids; `DomainAuthCheck.DKIMStatus`;
  `Identity.AgencyID`; the recovery code counts on `TwoFAStatus`;
  `FormsConfig.TriageAvailable`; `CampaignSegmentsResult.Withdrawn` and
  `Contacted`; and the workspace ids on the pool link and cloud link
  types.

- `BillingService.PremiumPool` and `SetPremiumPool` ask for the current
  catalog (`?catalog=2`). Without it the server reports nothing for sale.
- `UniboxListParams.Unseen` set to false asked for nothing; it now asks for
  read threads only (`read_state=read`).
- `UniboxService.SetThreadLabels` with a nil slice sent `null`, which the
  server now refuses; it sends `[]` to clear the labels.
- `ReplyIntentSettings` carries `CRMTaskIntents`, `HoldOnOutOfOffice`,
  `OutOfOfficeHoldDays` and `StopAllCampaignsOnReply`, which
  `OutreachService.Get` returned but the SDK dropped.

- `ConsentInfo` decodes `withheld_scopes`, `organization_name`, `verified`
  and `self_registered`, which `OAuthAppService.AuthorizeDetails` returned
  but the SDK dropped.

- `Error.Error()` printed an empty message for a status with no standard text
  and no body, such as the 499 the server answers when the caller hung up. It
  now says "Client Closed Request" or "unexpected status".

- `OAuthAppService.UploadLogo` sent the multipart part as `logo`; the server
  reads `file`, so every upload failed.

### Added

- Sender allocation: `Priority`, `AllocationMode`, `AllocationWeight` and
  `ReservedSlots` on `Campaign`, and `SenderAllocation` on the create, update
  and estimate params. `CampaignService.SenderCapacity` forecasts how shared
  mailboxes split today between campaigns and previews a change, and
  `SocialService.Capacity` does so for a social account.
- `Campaign.ESPRules` (`ESPRules`, `ESPRule`, the `ESPRule*` and `ESPFamily*`
  constants) to skip, cap or pick senders for one recipient provider, with
  `LeadStatusSkipped`, `CampaignLeadCounts.Skipped`,
  `CampaignLeadSupply.WaitingOnProviderLimit` and `SendCodeProviderSkipped`.
- `ExcludeContacted` and `MaxPerCompany` on campaigns, and
  `StepInput.Variants` for A/B arms on a seeded step.
- External replies: `CampaignService.RecordExternalReply`,
  `BulkRecordExternalReplies` and `UndoExternalReply`,
  `ContactCampaignState.ExternalReply`,
  `CampaignAnalyticsTotals.ExternalReplies` and `TotalResponses`, and the
  `TimelineExternalReply` events.
- Guarded writes that refuse when the record changed since it was read:
  `CampaignService.EffectiveLeadHold`, `BulkLeadHolds`, `ResumeLeadIfHeld`,
  `BulkResumeLeadsWith`, `CampaignLeadPauseParams.OnlyIfUnheld` and
  `CampaignLeadBulkHoldParams.ExpectedHolds`;
  `CampaignService.LinkInitialSegments`;
  `TestEmailParams.ExpectedAttachmentIDs`;
  `ContactService.SaveImportDraftIf` and `StartImportIf`;
  `AutomationTestParams.ExpectedUpdatedAt`; and
  `UniboxService.ApproveReviewedAgentDraft`.
- `TemplatePreviewParams.SavedCopy`, and `SavedCopy`, `VariantID`, `Missing`
  and `HTMLFindings` on `TemplatePreviewResult`.
- Unibox: `UniboxService.ReplyHistory`, `Peek`, `MarkThreadsSeen` and
  `SnoozeMany`; `ForwardMessageID`, `QuoteMessageID` and `QuoteHistoryIDs` on
  `UniboxReplyParams`; `UniboxListParams.CampaignID` and
  `UniboxThread.CampaignID`; the thread-row fields `AnswersMailboxID`,
  `SentCopy`, `ReplyParentID` and `ExcludeFromReply` on `UniboxMessage`; and
  `BodyHTML` on compose drafts.
- `Organization.InboxReplyRules` (`InboxReplyRules`) and
  `AgentDraft.AutomaticReply`.
- `AssistantService.Autonomy` and `SetAutonomy` (`AgentPolicy`) for what AI
  agents may do without asking, `AgentTool.Risk` and `Execution`,
  `AgentEventToolSecret`, `SkillService.Builtins`, and the MCP `SearchTool`.
- Email sign-in: `AuthService.StartEmailSignIn` and `VerifyEmailSignIn`, with
  `AuthConfig.EmailSignIn`. Agent sign-in: `StartAgentSignIn` and
  `VerifyAgentSignIn`, with `PermAgentSignIn`. `ResetPasswordConfirmWith`,
  `LoginParams.Acquisition` and `CLIAuthRequest.GrantedScopes`.
- Warmup days when connecting mailboxes: `WarmupDays` on `SMTPIMAPParams`,
  `ConnectSMTPIMAPParams`, `MailboxImportSettings` and
  `MailboxOAuthStartParams` (`EmailService.StartOAuthWith`),
  `MailboxImportSettings.UpdateExistingWarmupDays` and
  `ViewMailboxWarmupDays`.
- `EmailService.ReapproveMicrosoftGrant` and `DomainGrant.CoversTenant`,
  `VendorLinkCompleteParams.AutoAdd`, and the link session ids on
  `VendorLinkStart` and `SocialLinkStart`.
- `SocialService.ResumeInvites` with `SocialAccount.InvitePause`, and the
  accounts a plan includes: `SocialPrice.IncludedAccounts`, and `Included` on
  `SocialAccountBilling` and `SocialConnectQuote`.
- Store: `StoreStatus.MailboxRenewalWithoutAutoReload` and
  `NextBundleUnavailable`, and `StoreNextBundle.AutoReloadEnabled`.
- Selecting by search: `All`, `Filters` and `Exclude` on
  `ContactBulkUpdateParams` and `ContactVerificationParams`, and
  `SegmentService.SetMembersOf`. `ContactSearchParams.MailHosts`,
  `ContactUpdateParams.Email` and
  `ContactBulkUpdateParams.SkipActiveInOtherCampaigns`.
- `SendLifecycleState.AdvisorCap` and `AdvisorReason`,
  `SuppressionAddResult.Unchanged`, and the dollar limits on
  `CreditSettingsParams`.
- The remaining error codes the server answers, in `errors_codes.go`: the
  guarded write, sign-in, placement, CRM, Salesforce, Apollo, lead finder,
  invitation, suspension, cloud link and pool link refusals.

- Bulk campaign actions: `CampaignService.BulkStart`, `BulkStop` and
  `BulkDelete` (`CampaignBulkParams`, up to 100 campaigns), and
  `BulkPauseLeads` and `BulkResumeLeads` (`CampaignLeadBulkHoldParams`, up to
  500 leads). Each answers a `BulkMailboxResponse` row per campaign or lead.
  They need `PermBulkCampaigns` beside the single route's scope.
- `CampaignService.AppendStep` (`POST /campaigns/:id/steps/append`) adds a
  step after the last one and links them in one transaction.
- `EmailService.BulkUpdate` (`POST /emails/bulk/update`) applies one update
  body to up to 500 mailboxes.
- `EmailService.CreateMicrosoftConsentLink` (`MicrosoftConsentLink`): a
  single-use link through which a Microsoft 365 administrator approves a
  grant without a Warmbly session.
- GraphKit: `EmailService.PrepareGraphKitVendorLink` (`VendorLinkPrepared`),
  `StartGraphKitVendorAccount` and `VendorMailboxPage`
  (`VendorMailboxPageParams`, with the available counts);
  `VendorConnection.GraphKitAccount`, `VendorMailbox.ViaConnection` and
  `ImportID`, and `VendorImportParams.NewOnly` and `AllNonAdmin`.
  `SocialService.GraphKitConnection` (`GraphKitConnection`, the
  `GraphKitReason*` constants), `StartGraphKitLink` and
  `CompleteGraphKitLink`, and `SocialStatus.Stale`.
- `EmailService.CheckCertificates` and `ConfirmCertificates`
  (`ConfirmCertificatesParams`) for an SMTP/IMAP mailbox's TLS pins.
- `ContactService.Email` reads one sent email's mailbox copy without
  marking it read.
- Unibox: `UniboxService.ListWaitingOnMe`, `ThreadAgentDrafts`, and
  `UniboxListParams.Sort`, `ReadState` and `WaitingOnMe` (with the
  `UniboxSort*` and `UniboxReadState*` constants);
  `UniboxThread.AIDraftSkipReason`.
- `OutreachService.Merge` (`PATCH /outreach/settings/merge`) changes only the
  named settings.
- `AuthService.SetSendPreferences` (`SendPreferences`) with
  `DraftOnEmptyReply`, and `User.DraftOnEmptyReply`.
- `Organization.AILanguage` and `InboxAgentAllReplies`, and both on
  `OrganizationUpdateParams`. `Group.ClearOnReply`, and on
  `GroupCreateParams` and `GroupUpdateParams`.
- OAuth reviewed consent: `ConsentInfo.Issuer`, `OrganizationID` and
  `RequiresAllScopes`, and `AuthorizeParams.OrganizationID` and `Issuer`,
  which make `Authorize` send the reviewed form.
- Managed placement: `PlacementPanelManaged`,
  `PlacementService.OverviewForSender`, `PlacementOverview.Managed` and
  `ManagedEnabled`, `PlacementTestParams.GapMinutes`, and `GapMinutes`,
  `ManagedIncomplete` and `ManagedProviders` on `PlacementTest`.
- Premium pool: `PremiumPool.Unlimited` and `CurrentChargeCents`, and
  `PremiumPoolSizeOffer.Unlimited` and `BusinessDiscount`.
- Store: `StoreStatus`, `StoreQuote` and `StoreOrder`
  `AfterFirstYearIncreaseMicros`, `StoreOrder.MailboxCount` and
  `RecurringMonthlyMicros`, `StoreMailbox.AfterFirstYearMonthlyMicros` and
  `FailureReason` (`StoreFailureDomainInUse`), `StoreDomain.ParentDomain` and
  `StoreConnectSubdomain`.
- `AutoReloadState.StoreManaged` and `MinimumUSD`; `Agency.CanAddClients`;
  `WarmupPlacementReport.FirstConversations` (`FirstConversationPlacement`).
- Webhooks: `EventThreadArchived` with `ThreadArchivedPayload`, and
  `Webhook.ManagedBy` for a GraphKit connection's callback.
- Scopes `PermReadTeam`, `PermManageTeam` and `PermGraphKit`.
- Error codes `ErrCodeDraftSendUncertain`, `ErrCodeMailboxImportInProgress`,
  `ErrCodePlacementDailyBudget`, `ErrCodePlacementManagedUnavailable`,
  `ErrCodePlacementManagedCopy`, `ErrCodeAgencyPlanRequired`,
  `ErrCodeAgencyClientOnTrial` and `ErrCodeConnectMethodUnavailable`, and
  `ReasonIdempotencyInProgress` for the `conflict` a still-running
  idempotent request answers.
- `CompanyEnrichService` (`Client.CompanyEnrich`): `Query` runs one
  CompanyEnrich operation (the `CompanyEnrich*` constants) through a
  connected account, and `EnrichContact` saves the profile fields it finds on
  an existing contact. `ProviderCompanyEnrich`, and the twelve
  `ErrCodeCompanyEnrich*` codes.
- Store, Cloudflare DNS connections: `StoreService.LookupDomain`,
  `ChangeConnection`, `ListCloudflareAccounts`, `ConnectCloudflareAccount`,
  `StartCloudflareSignIn` and `DisconnectCloudflareAccount`.
  `StoreConnectCloudflare`, `StoreConnectDomainParams.CloudflareAccountID`,
  `StoreDomainConnection.DNSProvider` and `RecordsCheck`. The
  `ErrCodeCloudflare*` codes and `ErrCodeConnectionUnchangeable`.
- `StoreSignIn.AppPassword`, `IMAP`, `SMTP`, `TOTPSecret`, `TOTPCode` and
  `TOTPExpiresAt`.
- `CampaignService.ReorderSteps` (`PATCH /campaigns/:id/steps/reorder`),
  `Campaign.StepOrderLocked`, and `ErrCodeInvalidStepOrder`,
  `ErrCodeStepOrderNoSubject`, `ErrCodeStepOrderBranched`,
  `ErrCodeStepOrderStarted` and `ErrCodeStepOrderCampaignActive`.
- `StopOnCompanyReply` on `Campaign`, `CampaignCreateParams` and
  `CampaignUpdateParams`.
- Linked GraphKit workspaces as an inbox vendor:
  `EmailService.StartGraphKitVendorLink`, `CompleteGraphKitVendorLink` and
  `SetVendorAutoAdd`, with `MailboxVendorGraphKit`, `MailboxVendor.Link`,
  `VendorConnection.AutoAdd`, `VendorMailbox.Admin` and `Authorizing`, and
  `ErrCodeMailboxVendorGraphKitUnavailable` and
  `ErrCodeMailboxVendorGraphKitNotLinked`.
- OAuth launch consent: `OAuthAppService.RevokeAuthorizedAppLaunch` and
  `RevokeWorkspaceAuthorizationLaunch`, `AuthorizeParams.LaunchCampaigns`,
  `ConsentInfo.LaunchCampaigns` (`OAuthLaunchOption`), and
  `LaunchCampaigns` and `SelfRegistered` on `AuthorizedApp` and
  `LaunchCampaigns` on `WorkspaceAuthorization`.
- `ContactService.CustomFieldsWithFilterTypes`, which also returns the filter
  types the server offers, and the `FilterNotEqual` and `FilterNotContains`
  match modes.
- `Email.ExternalWarmup` and `EmailUpdateParams.ExternalWarmup`.
- `ViewMailboxImport` with its `MailboxImportViewLayout`.
- `ProviderMailVeri`.
- Send diagnostics `SendCodeSendNotDue`, `SendCodeSendNotStarted`,
  `SendCodeThreadParentUnsent` and `SendCodeThreadParentUnconfirmed`.
- Error codes the server already returns: the pool link refusals
  (`ErrCodePoolLinkClosed`, `ErrCodePoolLinkSubscriptionRequired`,
  `ErrCodePoolLinkCleartextMailbox`, `ErrCodePoolLinkInstanceURL`,
  `ErrCodePoolLinkRemovalInProgress`), `ErrCodeCloudWarmupNotApplied`,
  `ErrCodeMailboxCloudUnenrollFailed`, the refused mailbox connects
  (`ErrCodeMailboxAuthRefused`, `ErrCodeMailboxUnreachable`,
  `ErrCodeMailboxTLSFailed`, `ErrCodeMailboxServerDeclined`), the lead CC
  refusals (`ErrCodeLeadCC*`), `ErrCodeLeadSyncTargetNotFound`,
  `ErrCodeContactEmailTaken`, `ErrCodeAIGenerationFailed`,
  `ErrCodeCLIAuthScopes`, `ErrCodeCLIAuthScopesRole` and
  `ErrCodeIdempotencyKeyRequired`.

- `SocialService` (`Client.Social`) for the `/social` API: status and the
  channel catalog, linking a GraphKit workspace, the connect quote and connect
  sessions (create, method, resend, sign-in, answer, cancel), accounts (list,
  get, update, pause, resume, resync, remove), voice note uploads, LinkedIn
  search (catalog, search, typeahead, URL parsing, the AI query builder,
  imports with background email lookup), saved searches, profiles, a
  contact's social activity, and conversations with their messages, replies
  and read state. Lists use the `Page` iterator and every enum decodes
  unknown values. Reads need `PermReadSocial`, changes `PermManageSocial`;
  seat charges and removals also need manage-billing.
- Social steps and handles: `Contact.Social` (`ContactSocial`), `Social` on
  `ContactInput` and `ContactUpdateParams` (`ContactSocialPatch`, where
  a nil channel clears it), `ImportTargetSocial` and
  `ImportTargetSocialConsent`, `SocialStep` for a step action of type
  `StepActionSocial`, `StepInput.Kind` and `StepInput.Action`, and
  `CampaignAnalytics.Social` (`SocialCampaignStats`).
- `CampaignService.SocialAccounts` and `SetSocialAccounts`, with
  `Campaign.SocialAccountIDs` and `Campaign.SocialMissingHandleCount` from
  `Get`.
- The Premium pool: `BillingService.PremiumPool`, `PreviewPremiumPool` and
  `SetPremiumPool`, `EmailService.SetPremiumPoolPreference`,
  `Email.PremiumPoolAdmittedAt`, `Email.PremiumPoolPreference`,
  `Email.WarmupTier`, `Subscription.PremiumPoolSize` and
  `Plan.PremiumPoolIncluded`.
- The warmup volume mode: `Email.WarmupVolumeMode` and
  `EmailUpdateParams.WarmupVolumeMode` (`WarmupVolumeAuto`,
  `WarmupVolumeManual`).
- `StoreStatus.SalesPaused`, `StoreStatus.MailboxOrdersPaused`,
  `StoreNextBundle.SocialSeats` and `UniboxOverview.SocialUnread`.
- API key scopes `PermReadSocial` (bit 34, in `PermReadOnly`) and
  `PermManageSocial` (bit 35, in `PermFullAccess`).
- Gateway: `EventSocialAccountUpdated`, `EventSocialConnectionUpdated`,
  `EventSocialLinkUpdated`, `EventSocialMessage`, `EventSocialImportUpdated`
  and `EventSocialActionUpdated` with the `SocialEvent` payload, and
  `IntentSocial`.
- Error codes for social refusals, the Premium pool, campaign starts with
  social steps (`social_accounts_required`, `social_needs_mailbox`), paused
  store purchases (`store_sales_paused`, `mailbox_orders_paused`) and
  `invalid_channel`.
- Audit catalogue: `AuditEntitySocialAccount`, `AuditEntitySocialLink` and
  `AuditEntityLinkedInSavedSearch`.

- `StoreService` (`Client.Store`) for the `/store` API: status and domain
  search, the registrant, quotes and orders, purchased and connected domains
  (renew, transfer out, connection check and regenerate, remove), DNS records,
  the Microsoft 365 approval link, purchased mailboxes (update, photo, cancel,
  resume, sign-in) and profile photos. Money is in int64 micros and every
  enum decodes unknown values. Reads need `PermReadStore`, changes
  `PermManageStore`; charging routes also need manage-billing.
- `AgencyService.Store` for the purchased domains and mailboxes across an
  agency's clients.
- Campaign lead review on `CampaignService`: `Review`, `SetReview`,
  `ReviewLeads` (cursor paged), `ApproveReviewLeads`, `ReopenReviewLeads` and
  the paid `WriteReviewAI` pass, plus per-lead email copy with `LeadEmails`,
  `SetLeadEmail`, `ResetLeadEmail` and `WriteLeadEmailAI`.
  `Campaign.ReviewLeads` (read-only) and the `LeadHoldReview` hold source.
- `TemplatePreviewResult.AIBlocks`, `Lead` and `Personalized`.
- `EmailService.PartnerMailboxes` (`GET /emails/partner`) for a workspace a
  partner manages, with the `PartnerEnablement*` constants.
- `BillingService.CreateCardSetupIntent`, `AdoptCardSetup`,
  `BalanceWithBurn` (`BalanceState.Burn`) and
  `CreditTransactionsInCategory` with `CreditCategoryStore`.
- The 3% card processing fee: `BalanceTopUpBounds.FeeBps`,
  `BalanceTopUp.ChargedUSD`, `BalanceState.StripePublishableKey` and
  `AgencyAITopUpLimits.FeeBps`.
- AI spending from the balance: `CreditSettings.AIOverageEnabled`,
  `AIOverageMonthlyLimitUSD` and `AIOverageMonthlyLimitMicros`, the matching
  `CreditSettingsParams` fields with `ClearAIOverageLimit`, and
  `CreditUsage.AIFromBalanceMonthUSD`.
- `Error.Details` with `Error.DecodeDetails`, `Error.SetupURL`,
  `StorePriceChangedQuote` and `StoreContactFields`, for the store refusals
  that carry more than a code.
- Fields: `Email.Purchased` and `Email.PurchaseCancelledAt`,
  `DomainGrant.Purchased`, `SegmentIDs` on forms and on Apollo and Salesforce
  import sources (and their params), `MailboxSyncPolicy.FullCheckSeconds`,
  `User.ContactEmail` and `User.PartnerAccount`, and
  `OrganizationWithLimits.Partner` (`PartnerManagedRef`).
- API key scopes `PermReadStore` (bit 32, in `PermReadOnly`) and
  `PermManageStore` (bit 33).
- Gateway: `EventStoreOrderUpdated`, `EventStoreDomainUpdated` and
  `EventStoreMailboxUpdated` with the `StoreEvent` payload, and `IntentStore`.
  They need manage-emails.
- Error codes for the store, AI spending from the balance
  (`ai_allowance_used`, `ai_overage_limit_reached`), partner-managed
  workspaces (`organization_suspended`, `organization_cancelled`,
  `partner_managed`, `partner_account`, `partner_managed_mailbox`),
  `invalid_category`, `payment_failed` and `lead_step_sent`.
- Audit catalogue: `AuditActionApprove`, `AuditEntityStoreOrder`,
  `AuditEntityStoreDomain` and `AuditEntityStoreMailbox`.

- `AgencyService` (`Client.Agency`) for the `/agency` API: agencies and plans,
  staff and invitations, client workspaces with monthly send and AI caps, the
  shared send pool and AI balance with transfers into clients, the overview,
  mailbox list and cross-client inbox, migrations, inbox vendor accounts,
  checkout, plan changes and top-ups, the white-label brand, portal theme and
  portal domain, and agency API keys. `WithAgencyOrganization` lets an agency
  key act in one client workspace. Agency scopes: `PermAgencyRead`,
  `PermAgencyManageClients`, `PermAgencyReadUsage`, `PermAgencyTransferAI`,
  `PermAgencyMigrate` (together `PermAgencyAll`).
- `ReportService` (`Client.Reports`) for client reports: create, update,
  delete, preview, share links and email schedules. Needs `PermManageReports`
  to write and `PermReadAnalytics` to read.
- `ToolMigrationService` (`Client.ToolMigrations`) to bring data over from
  another outreach tool: providers, create and scan, start, cancel, link
  senders and dismiss. Needs `PermImportTools`.
- Partnership mailbox connect API on `EmailService`: `ConnectMailboxSMTPIMAP`,
  `ConnectMailboxSMTPIMAPBulk`, `ConnectMailboxOAuth`,
  `ConnectMailboxOAuthBulk`; single-use sign-in links (`CreateConnectLink`,
  `ListConnectLinks`, `GetConnectLink`, `RevokeConnectLink`); the workspace's
  own mailbox OAuth apps (`ListMailboxOAuthApps`, `PutMailboxOAuthApp`,
  `DeleteMailboxOAuthApp`); client connect links (`CreateClientLink`,
  `ListClientLinks`, `ClientLinkUses`, `RevokeClientLink`). Needs
  `PermConnectEmails`, except client links, which use the email scopes.
- Warmup filter tag: `EmailService.WarmupFilterTag`, `SetWarmupFilterTag`,
  `ClearWarmupFilterTag`.
- Mailbox imports on `EmailService`: `PreviewImport`, `CreateImport`,
  `ListImports`, `GetImport`, `ImportRows`, `FixImportRow`, `RetryImport`,
  `CancelImport`, `DismissImport`, `DownloadImportFailures`.
- Domain-wide administrator grants for Google Workspace and Microsoft 365:
  `GrantConfig`, `ListGrants`, `StartGoogleGrant`, `FinishGoogleGrant`,
  `StartMicrosoftGrant`, `FinishMicrosoftGrant`, `GetGrant`, `CheckGrant`,
  `DeleteGrant`, `GrantUsers`, `ConnectGrantUsers`, plus `SigninMigration`,
  `Signin` and `SwitchToAppPassword`.
- Sending domains: `ListDomains`, `BulkSetupDomains`, `TrackingSuggestion`,
  `SetDomainTracking`, `SetDomainRedirect`, `VerifyDomainRedirect`,
  `VerifyRedirectWebsite`, `DeleteDomainRedirect`,
  `SetDomainVendorForwarding`, `SetDomainVendorTracking`.
  `TrackingDomainStatus` gains `TXTName` and `TXTValue`.
- Inbox vendor connections: `VendorCatalog`, `ListVendors`, `CreateVendor`,
  `UpdateVendor`, `DeleteVendor`, `VendorMailboxes`, `ImportVendorMailboxes`,
  `ReconnectVendorMailboxes`, `VendorReconnectStatus`.
- `CampaignService.CopyToWorkspaces`, `TemplateService.CopyToWorkspaces` and
  `CampaignService.LeadTimezones`. `Campaign.TimezoneMode` and
  `Campaign.WarmupGraduation`, with matching create, update and estimate
  params, and the `campaign_ramp` estimate bottleneck.
- `OrganizationService.LeaveAgency` and the workspace brand (`Brand`,
  `UpdateBrand`, `ResetBrand`, `UploadBrandLogo`, `DeleteBrandLogo`);
  `OrganizationWithLimits.Agency` and `Member.Agency`.
- Member access restrictions: `OrganizationService.MemberAccess`,
  `SetMemberAccess`, `SuggestedSenders`; `Member.AccessScope`, `Member.Access`,
  `Member.ScopeActions`; `InviteMemberParams.Access` and `Invitation.Access`.
- `BillingService.Balance`, `TopUpBalance`, `BalanceCheckout`,
  `SetupPaymentMethod`, `UpdateAutoReload`, `BalanceInvoices`, `PlanOffers`
  and `CheckoutPlanOffer`. `Plan` gains `PriceYearly`, `MonthlyAllowanceUSD`,
  `MonthlySendPool` and `AgencyAIAllowanceUSD`; `Subscription` gains
  `ManagedByAgencyID`.
- `OAuthAppService.WorkspaceAuthorizations` and
  `RevokeWorkspaceAuthorization`; `AssistantService.ToolPolicies` and
  `RevokeToolPolicy`.
- The Slack panel on `IntegrationService`: `SlackStatus`, `SlackChannels`,
  `UpdateSlackSettings`, `PreviewSlackLink`, `ConfirmSlackLink`,
  `StartSlackLinkVerify`, `SetSlackDMNotifications`, `UnlinkSlack`,
  `RemoveSlackLink`. `AuthService.ViewPreferences`, `SaveViewPreferences` and
  `ResetViewPreferences` for saved list layouts.
- `CloudLinkService.SetMailboxParticipation`; `CloudLinkMailbox` gains
  `Legacy`, `IndependentSMTP`, `EnrollmentState`, `StandingObservedAt`,
  `SettingsObservedAt` and `Executor`.
- Lead finder: `LeadEnrichParams.WebSearch`, `LeadEnrichmentRun.WebSearch`,
  `LeadSite.ReadVia` and `LeadSite.Unread`; `ProviderJina`.
  `FormsDomainStatus.EdgeRecords`, `SegmentFieldSpec.OptionLabels`, the
  positive-reply, placement and inbox-action notification categories.
- Gateway: the `EMAIL_BOUNCED` event (`EventEmailBounced`, decoded as an
  `EngagementEvent`) and the `portal_session_restricted` join refusal
  (`JoinReasonPortalSessionRestricted`).
- About 200 `ErrCode*` constants for the agency, connect, client link, report,
  tool migration, brand, copy, balance, member access, Slack, saved view,
  mailbox import, grant, sending domain and vendor refusals, plus
  `ErrCodeContactLimitReached` and `ErrCodeInitialPasswordWebOnly`.
- Audit entity types `mailbox_oauth_app`, `mailbox_connect_link`, `agency`,
  `workspace_brand`, `client_connect_link`, `client_report` and
  `tool_migration`.

- `Client.Leads` (`LeadService`): the lead finder, covering search, query
  (cursor paginated), facets, points, enrichment, export, saved searches,
  people and bulk edits. Finder statuses are `LeadFinderStatus*`.
- `Client.Placement` (`PlacementService`): overview, coverage, tests, batches
  and seeds for inbox placement.
- `Client.Salesforce`, `Client.Apollo`, `Client.Clay`, and CRM mode on
  `CRMService` (settings, metadata, owners, sync health and retry, backfill,
  contact link and refresh, list import, bulk task update and delete).
- `Client.EmailImages`, `TemplateService.Analyze`, `IntegrationService`
  `RotateInboundURL`, `SetSigningKey`, `PushSelection`, `StartOAuthWith`,
  `Community` and `CommunityApp`.
- Background contact imports on `ContactService`: `CreateImport`,
  `ListImports`, `GetImport`, `SaveImportDraft`, `AnalyzeImport`,
  `StartImport`, `CancelImport`, `DownloadImportFailures`.
- Mailboxes: `BulkDelete`, `BulkSetStatus`, `BulkWarmup`, `Identity`,
  `RefreshIdentity`, `Certificates`, `ResumeSending`, `UpdateSyncSettings`,
  `SetDirectTracking`, plus the new `Email` and `EmailUpdateParams` fields.
- Campaigns: lead hold, pause and resume, lead CC and suggestions, `SendPlan`,
  `WarmupPlacement`, placement monitor, and new campaign, step and estimate
  fields.
- Analytics: `DirectMail`, `InboxTagging`, `WarmupPlacement`,
  `DashboardFiltered`, `CampaignRange`, `AccountsPage`.
- Unibox `MoveFolder` and `UpsertThreadDraft`; `APIKeyService.Delete`
  (permanent); OAuth app `SetLogo`, `RemoveLogo`, `Listing`, `PutListing`,
  `DeleteListing`.
- Auth: linked identities, password link, recovery-code regeneration, initial
  password login, SSO link, reset-password session and the reauth family.
- Gateway events `DIRECT_EMAIL_OPENED`, `DIRECT_EMAIL_CLICKED`,
  `WARMUP_PLACEMENT`, `WARMUP_ACTIVITY`, `MAILBOX_IMPORT_PROGRESS`,
  `CONTACT_IMPORT_PROGRESS`, `PLACEMENT_TEST_UPDATED` and `CRM_SYNCED`, the
  intents `IntentPlacement`, `IntentImport` and `IntentCRM`, new join-refusal
  reasons, and new engagement, task and billing event fields. Unknown event
  types still decode.
- `Error.Reason`, about 40 `ErrCode*` constants and the `SendCode*` send
  admission diagnostics.
- `PermAppGrantable`, `PermissionCatalog.Grantable` and `AppScopes`.
- Eighteen audit entity types, new webhook payload types and
  `WebhookEventDescriptor.Deprecated`, and `OAuthApp.SuspendedAt` and
  `SuspendedReason`.

## [0.3.1] - 2026-09-07

Picks up the API changes that landed while 0.3.0 was being prepared. Additive,
so nothing needs touching at a call site.

### Added

- `CampaignStatusChange.WaitingForLeads`, which `POST /campaigns/:id/start` now
  returns. It is true when the start found nothing left to send, so a caller
  learns the campaign is parked and waiting without a second fetch.
- `ErrCodeNoLeads` and `ErrCodeNoRemainingLeads`, the two refusals a start can
  answer with.

### Changed

- Starting a campaign whose every lead has finished no longer re-completes it
  with a 400. The start turns `Continuous` on, leaves the campaign active and
  idle, and reports `WaitingForLeads`. `CampaignService.Start` documented that
  older behaviour, which is now wrong.
- A form linked to a campaign, or an automation that enrolls into one, turns
  `Continuous` on, as linking a segment already did.

## [0.3.0] - 2026-09-07

Reconciled the SDK with the current v1 API, covering the 484 server commits
since the 0.2.0 sync. Whole resources landed on the server in that window and
several existing shapes moved underneath the SDK. This release also fixes a
handful of methods that could never have worked.

Breaking changes are made directly rather than deprecated, as there is still no
public release. Expect to touch call sites.

### Added

- New services for resources the API grew: `client.Segments` (saved contact
  audiences, evaluated live, with per-contact overrides), `client.Suppressions`
  (the workspace do-not-contact list), `client.Forms` (hosted lead-capture
  forms, their submissions, assets and custom domain), `client.AgentTools` (the
  AI tool registry over plain HTTP, for function-calling agents that do not
  speak MCP), `client.WebsiteTracking`, and `client.PoolLink` /
  `client.CloudLink` for the self-hosted warmup pool link.
- Mailboxes: `Allowance` reports how many mailboxes a workspace may hold and
  why; `Hold` and `Release` take a mailbox in and out of campaign rotation;
  `SyncStatus` exposes the backfill and fair-use throttle state; `Behavior`,
  `UpdateBehavior` and `BehaviorPlan` drive humanlike sending; `RefreshAuthCheck`
  records a domain verdict rather than only reading one; `GetTrackingDomain` and
  `VerifyTrackingDomain` complete the custom tracking domain flow; bulk
  SMTP/IMAP connect and the two reconnect routes.
- Campaigns: `Estimate` projects recipients, capacity and finish date before a
  launch; `Duplicate`; `Forms`; `ListSegments` and `SetSegments`;
  `StartWithOptions` carries the acknowledgement that clears a list-risk
  refusal.
- Contacts: address verification (`VerificationOverview`, `RequestVerification`),
  `CampaignStates`, `Segments`, and a cursor-paginated `ListTimeline`.
- Sign-in: the browser single-sign-on start and exchange, the first-run claim,
  deployment capabilities via `AuthConfig`, instance version reporting, and the
  full CLI device-code flow with a `WaitForCLIAuth` helper.
- `APIKeys.RevokeSelf`, so a credential can always end itself.
- Workspace archives: export and import, with the download streaming to an
  `io.Writer`, plus the workspace risk posture.
- `Error.HasCode` and the `ErrCode*` constants, so a caller can branch on the
  specific refusal rather than on a status several refusals share.
- Gateway: typed `JoinError` with the server's code and reason slug, a
  `Permanent` method separating retryable refusals from final ones, automatic
  retry of a rate-limited join on the same socket, topic builders and
  `WithTopics`, a heartbeat watchdog, and the `CAMPAIGN_IDLE`,
  `ACCOUNT_SYNC_STATE`, `PAGE_HIT` and `FORM_SUBMISSION_CREATED` events.
- Webhooks: the `form.submitted` event, the richer dedicated `contact.created`
  payload, the `webhook.test` challenge payload, and `WebhookEvent.Into`.

### Fixed

- **`gateway.IntentAI` was `"AI"`**, which is a substring of `EMAIL` and
  `CAMPAIGN`. Intent matching is a substring test, so anyone filtering for AI
  events received nearly the entire stream. It is now `"AI_"`.
- **Gateway join-refusal codes were mapped wrongly.** 4003 and 4005 both
  resolved to `ErrForbidden`, and 4001, which the server never sends, was
  mapped at all. Corrected against the gateway's own `error_code/1`.
- **A client could get permanently stuck after a failed resume.** The
  `resume_failed` path left the sequence at the evicted position, so every
  later resume failed too. It now advances to the server's current sequence.
- **`Meetings.Create` decoded nothing.** The endpoint answers a wrapped
  envelope, so every field of the returned meeting was silently zero.
- **`Billing.Cancel` was unusable.** The endpoint binds a JSON body and the SDK
  sent none, so every call was refused with a 400.
- **Avatar uploads were wrong twice over.** Both endpoints read a part named
  `file`, not `avatar`, and answer a bare URL rather than the object.
- `EnsureReferralCode`, `PreviewInvitation` and `RegisterDeviceToken` each
  decoded a type the endpoint does not return.
- `ReferralEarning` carried invented fields; it now matches the wire.
- `Campaigns.UpdateAdvancedSettings` sent the wrong body key, so it silently
  changed nothing.
- The audit catalogue was badly stale: 5 actions and 8 entity types against the
  server's 30 and 49, with `AuditEntitySequence` carrying the wrong value.

### Changed

- **`Campaigns.Start` and `Campaigns.Stop`** return a `*CampaignStatusChange`.
  The endpoints answer a status envelope, never a campaign, so the previous
  `*Campaign` was always zero.
- **`Campaigns.UpdateAdvancedSettings` and `Outreach.Update`** return only a
  `*Response`; both endpoints answer 204 with no body.
- **`Email.LastSyncedAt` is now `*time.Time`.** It is null until the first sync,
  which previously failed to decode.
- **`Auth.Login` and `Auth.Register` return an `*AuthStep`.** Whether an emailed
  code step follows is the deployment's choice and is skipped on a known device,
  so the flow can finish in one call. Branch on `CodeRequired`.
- **`CRM.ListDeals` and `CRM.ListTasks`** take their own parameter types,
  exposing the pipeline, stage, status, contact, deal and assignee filters the
  server always accepted and the SDK never sent.
- `Billing.ValidateDiscount`, `PreviewPlanChange` and `AppliedDiscounts` return
  typed results instead of `map[string]any`.
- `Auth.UploadAvatar` and `Organization.UploadAvatar` return the avatar URL.
- Campaigns carry continuous sending (`Continuous`, `IdleSince`), guardrails,
  UTM tagging, unsubscribe mode and a `kind`; a campaign that runs out of leads
  now stays active and idle rather than finishing.
- Contact search and export filter by segment, engagement and verification
  status; the timeline carries page hits, link clicks with UTM parameters, and
  the client, device and location an engagement came from.
- Mailboxes carry `SaveToSent`, and the sending-domain authentication gate is
  modelled with `AuthFailingSince` and the `AuthState*` constants.

### Removed

- `DeviceToken`, which no route ever returned.

## [0.2.0] - 2026-08-05

Reconciled the SDK with the current v1 API. The previous release was written
against an earlier draft of the API and had drifted: several models, query
parameters and response envelopes no longer matched what the server sends, and
the webhook and gateway protocols were wrong outright. This release rebuilds the
SDK against the live surface.

Because there has been no public release, breaking changes are made directly
rather than deprecated. Expect to touch call sites.

### Added

- New services covering the rest of the customer-facing v1 surface:
  `client.Unibox`, `client.Advisor`, `client.CRM`, `client.Teams`,
  `client.Meetings`, `client.Integrations`, `client.Automations`,
  `client.LeadSync`, `client.Generation`, `client.Skills`, `client.Outreach`,
  `client.Deliverability`, `client.WarmupRouting`, `client.Tasks`,
  `client.AuditLogs`, `client.Folders` / `Tags` / `Categories`, `client.Meta`,
  `client.Auth` and `client.Billing`.
- Per-request options on every method: `warmbly.WithIdempotencyKey` for
  retry-safe sends, plus `WithRequestHeader` and `WithQueryParam`.
- `client.Do` as an escape hatch for endpoints this release does not model,
  with the same authentication, retries and typed errors as a generated method.
- Sign-in and session management through `client.Auth`, including two-factor,
  passkey listing, notification preferences and device tokens. These reach the
  routes an API key deliberately cannot.
- Multipart uploads: campaign attachments, contact import, avatars and OAuth
  application logos, via the new `warmbly.FileUpload`.
- Response metadata for `API-Version`, `Deprecation`, `Sunset`, `Warning` and
  `X-Idempotent-Replayed`.
- Pointer helpers (`warmbly.String`, `Int`, `Bool`, `Time`, …) for filling the
  optional fields of parameter structs inline.
- Many endpoints on existing services: mailbox bulk tagging, domain
  authentication checks and address verification; campaign advanced settings,
  A/B variants, attachments, preflight and sender pools; contact import and
  export, lookup, custom fields and AI research; template scoring, rendering,
  duplication and reordering; deliverability, comparison and per-mailbox
  analytics; API-key usage analytics and request logs; the webhook event
  catalog, delivery log, redelivery and throttle drops.

### Changed

- **Webhook signatures.** The header is `X-Warmbly-Signature`, not
  `X-Webhook-Signature`, and its value is `t=<unix>,v1=<hex>` over
  `"<timestamp>." + body` rather than a bare `sha256=` digest. The old scheme
  never validated a real delivery. `ConstructEvent` now also rejects a stale
  signature, which defeats replay; `ComputeWebhookSignature` takes the signing
  timestamp. `WebhookEvent.Event` is now `EventType`.
- **Gateway protocol.** The realtime gateway speaks Phoenix Channels over
  `/socket/websocket`, not the opcode protocol the previous release
  implemented. `gateway.New` now takes an organization id, intents are event
  family strings rather than a bitmask, and resumption is by sequence number.
  Nothing in the previous gateway package could connect.
- **API-key and OAuth-application scopes** are a `uint64` bitmask built from the
  new `warmbly.Perm*` constants, not a string slice. `APIKey` gained
  `Can`/`CanAny`, and `APIKeyService.Permissions` returns the server's catalog
  and presets.
- **List filters.** Mailbox and campaign search use `q` (`Query`), not
  `search`; the mailbox `provider`/`status` filters and the campaign `status`
  filter never existed and are gone. Campaign lists filter by `Folder`.
- **Contact search** carries pagination in the query string and filters in the
  body, and returns a `ContactPage` with the facet counts the API sends on the
  first page. `Contacts.Get` returns the hydrated `ContactDetail`.
- **Response shapes** corrected throughout, most consequentially: `SendResult`
  is `{task_id, scheduled_at, send_mode}`; `WarmupBanStatus` reports
  `Blocked`/`CanAppeal`/`HealthState`; `Webhooks.List` returns endpoints plus
  the event catalog and is not paginated; `Templates.List` is not paginated;
  `Campaigns.Senders` returns `[]CampaignSender`, not `[]string`.
- **Analytics** takes explicit periods and date ranges rather than an
  `AnalyticsRange`, and its models match the server's actual payloads.
- `Organization.Current` returns `OrganizationWithLimits`; members, roles and
  invitations are modelled properly, and permissions are a bitmask with
  `Member.Can`.
- `Campaigns.CreateStep` takes no body — it appends a blank step, which
  `UpdateStep` then fills in.

### Removed

- `Webhooks.Get`, which has no route on the server.
- `gateway.Opcode`, `gateway.Intent` as a bitmask, and the `IntentsAll` /
  `IntentsDefault` presets.
- `AnalyticsRange`, `StepParams`, `CampaignTestEmailParams` and the other
  parameter types replaced by ones matching the API.

### Notes

Every route on the customer-facing v1 surface is now reachable through a typed
method. Deliberately out of scope: the platform admin API (`/admin`), the
internal worker API, the signed task-queue endpoints, and `POST /v1/mcp` — the
last is an MCP transport rather than a REST resource, and is meant to be driven
by an MCP client.

## [0.1.0] - 2026-06-15

Initial release of the official Go SDK for Warmbly.

### Added

- Typed REST client with services hanging off the client for all API surfaces:
  API keys (`client.APIKeys`), OAuth applications (`client.OAuthApps`), email
  accounts and mailbox warmup (`client.Emails`), campaigns and steps
  (`client.Campaigns`), contacts (`client.Contacts`), webhooks
  (`client.Webhooks`), templates (`client.Templates`), analytics
  (`client.Analytics`), and organization (`client.Organization`).
- API-key authentication via `warmbly.WithAPIKey` and OAuth 2.1 authentication
  via `warmbly.WithAccessToken` / `warmbly.WithTokenSource`.
- Full OAuth 2.1 client flows: authorization-code with PKCE
  (`warmbly.OAuth2Config`) and client-credentials
  (`warmbly.ClientCredentialsConfig`).
- Automatic retries with jittered exponential backoff that honours the
  `Retry-After` header, plus rate-limit header parsing exposed on the client.
- Cursor pagination with a Go 1.23 auto-paging iterator via `page.All(ctx)`.
- Typed errors decoded from the API as `*warmbly.Error`, matchable with
  `errors.Is` against sentinels such as `warmbly.ErrNotFound`,
  `warmbly.ErrUnauthorized`, and `warmbly.ErrRateLimited`.
- Webhook HMAC-SHA256 signature verification via
  `warmbly.VerifyWebhookSignature` and `client.Webhooks.ConstructEvent`.
- Real-time gateway client (subpackage `gateway`) with a persistent
  connection, intent-based subscriptions, typed event handlers, automatic
  heartbeat, session resume, and automatic reconnect. Session termination is
  observable via `Done()` and `Err()`.
- Zero external dependencies: the entire module uses only the Go standard
  library, with the RFC 6455 WebSocket protocol implemented in an internal
  package.

[Unreleased]: https://github.com/warmbly/warmbly-go/compare/v0.4.0...HEAD
[0.4.0]: https://github.com/warmbly/warmbly-go/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/warmbly/warmbly-go/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/warmbly/warmbly-go/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/warmbly/warmbly-go/releases/tag/v0.2.0
[0.1.0]: https://github.com/warmbly/warmbly-go/releases/tag/v0.1.0

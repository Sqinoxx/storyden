package openapi_rbac

import "github.com/Southclaws/storyden/app/resources/rbac"

type OperationPermissions interface {
	GetVersion() (bool, *rbac.Permission)
	GetSpec() (bool, *rbac.Permission)
	GetDocs() (bool, *rbac.Permission)
	GetSession() (bool, *rbac.Permission)
	GetInfo() (bool, *rbac.Permission)
	IconGet() (bool, *rbac.Permission)
	IconUpload() (bool, *rbac.Permission)
	BannerGet() (bool, *rbac.Permission)
	BannerUpload() (bool, *rbac.Permission)
	SendBeacon() (bool, *rbac.Permission)
	PresenceHeartbeat() (bool, *rbac.Permission)
	PresenceMemberList() (bool, *rbac.Permission)
	AdminSettingsGet() (bool, *rbac.Permission)
	AdminSettingsUpdate() (bool, *rbac.Permission)
	AdminOCRStats() (bool, *rbac.Permission)
	AdminOCRAssetList() (bool, *rbac.Permission)
	AdminOCRAssetSkip() (bool, *rbac.Permission)
	AdminOCRReindex() (bool, *rbac.Permission)
	AdminGenerateTagMeanings() (bool, *rbac.Permission)
	AdminTagBackfillStatus() (bool, *rbac.Permission)
	AdminTagBackfillStart() (bool, *rbac.Permission)
	AdminTagBackfillCancel() (bool, *rbac.Permission)
	AdminTagBackfillApply() (bool, *rbac.Permission)
	AdminSemesterBackfillStatus() (bool, *rbac.Permission)
	AdminSemesterBackfillStart() (bool, *rbac.Permission)
	AdminSemesterBackfillCancel() (bool, *rbac.Permission)
	AdminSemesterBackfillApply() (bool, *rbac.Permission)
	AdminStatistics() (bool, *rbac.Permission)
	AdminStatisticsCollectionGet() (bool, *rbac.Permission)
	AdminStatisticsCollectionDelete() (bool, *rbac.Permission)
	AdminStatisticsReport() (bool, *rbac.Permission)
	AdminStatisticsLive() (bool, *rbac.Permission)
	AdminStatisticsSearches() (bool, *rbac.Permission)
	AdminStatisticsPages() (bool, *rbac.Permission)
	AdminStatisticsFiles() (bool, *rbac.Permission)
	AdminStatisticsMarket() (bool, *rbac.Permission)
	AdminStatisticsMembers() (bool, *rbac.Permission)
	AdminStatisticsDiscussions() (bool, *rbac.Permission)
	AdminStatisticsMarkerList() (bool, *rbac.Permission)
	AdminStatisticsMarkerCreate() (bool, *rbac.Permission)
	AdminStatisticsMarkerDelete() (bool, *rbac.Permission)
	AdminStatisticsExams() (bool, *rbac.Permission)
	AdminStatisticsModeration() (bool, *rbac.Permission)
	AdminStatisticsTechnology() (bool, *rbac.Permission)
	AdminStatisticsSubjectFind() (bool, *rbac.Permission)
	AdminStatisticsSubject() (bool, *rbac.Permission)
	AdminStatisticsViewList() (bool, *rbac.Permission)
	AdminStatisticsViewCreate() (bool, *rbac.Permission)
	AdminStatisticsViewDelete() (bool, *rbac.Permission)
	AdminStatisticsWatch() (bool, *rbac.Permission)
	AdminStatisticsGoalCreate() (bool, *rbac.Permission)
	AdminStatisticsGoalUpdate() (bool, *rbac.Permission)
	AdminStatisticsGoalDelete() (bool, *rbac.Permission)
	AdminStatisticsAlertCreate() (bool, *rbac.Permission)
	AdminStatisticsAlertUpdate() (bool, *rbac.Permission)
	AdminStatisticsAlertDelete() (bool, *rbac.Permission)
	AdminStatisticsSubscriptionGet() (bool, *rbac.Permission)
	AdminStatisticsSubscriptionUpdate() (bool, *rbac.Permission)
	AdminStatisticsWeek() (bool, *rbac.Permission)
	AdminStatisticsWeekSend() (bool, *rbac.Permission)
	AdminServerMetrics() (bool, *rbac.Permission)
	AdminServerServices() (bool, *rbac.Permission)
	AdminStorageGet() (bool, *rbac.Permission)
	AdminStorageUpdate() (bool, *rbac.Permission)
	AdminServerErrorList() (bool, *rbac.Permission)
	AdminServerErrorResolveAll() (bool, *rbac.Permission)
	AdminServerErrorUpdate() (bool, *rbac.Permission)
	AdminServerErrorDelete() (bool, *rbac.Permission)
	AdminDriveFolderList() (bool, *rbac.Permission)
	AdminDriveFolderCreate() (bool, *rbac.Permission)
	AdminDriveFolderUpdate() (bool, *rbac.Permission)
	AdminDriveFolderDelete() (bool, *rbac.Permission)
	AdminDriveCredentialsGet() (bool, *rbac.Permission)
	AdminDriveCredentialsUpload() (bool, *rbac.Permission)
	AdminDriveCredentialsDelete() (bool, *rbac.Permission)
	DriveFolderList() (bool, *rbac.Permission)
	DriveFolderContents() (bool, *rbac.Permission)
	DriveFileDownload() (bool, *rbac.Permission)
	AccountList() (bool, *rbac.Permission)
	AuditEventList() (bool, *rbac.Permission)
	EmailQueueList() (bool, *rbac.Permission)
	EmailQueueRetry() (bool, *rbac.Permission)
	AuditEventGet() (bool, *rbac.Permission)
	ModerationActionCreate() (bool, *rbac.Permission)
	AdminAccountBanCreate() (bool, *rbac.Permission)
	AdminAccountBanRemove() (bool, *rbac.Permission)
	AdminAccountDelete() (bool, *rbac.Permission)
	AdminAccessKeyList() (bool, *rbac.Permission)
	AdminAccessKeyDelete() (bool, *rbac.Permission)
	AdminOAuthClientList() (bool, *rbac.Permission)
	AdminOAuthClientCreate() (bool, *rbac.Permission)
	AdminOAuthClientGet() (bool, *rbac.Permission)
	AdminOAuthClientUpdate() (bool, *rbac.Permission)
	AdminOAuthClientDelete() (bool, *rbac.Permission)
	AdminOAuthDeviceAuthorisationList() (bool, *rbac.Permission)
	AdminOAuthRefreshTokenList() (bool, *rbac.Permission)
	AdminOAuthRefreshTokenDelete() (bool, *rbac.Permission)
	OAuthRemoteDiscover() (bool, *rbac.Permission)
	OAuthRemoteConnectionList() (bool, *rbac.Permission)
	OAuthRemoteConnectionCreate() (bool, *rbac.Permission)
	OAuthRemoteConnectionAuthorize() (bool, *rbac.Permission)
	PluginList() (bool, *rbac.Permission)
	PluginAdd() (bool, *rbac.Permission)
	PluginGet() (bool, *rbac.Permission)
	PluginDelete() (bool, *rbac.Permission)
	PluginSetActiveState() (bool, *rbac.Permission)
	PluginGetLogs() (bool, *rbac.Permission)
	PluginCycleToken() (bool, *rbac.Permission)
	PluginUpdateManifest() (bool, *rbac.Permission)
	PluginDownloadPackage() (bool, *rbac.Permission)
	PluginUpdatePackage() (bool, *rbac.Permission)
	PluginGetConfigurationSchema() (bool, *rbac.Permission)
	PluginGetConfiguration() (bool, *rbac.Permission)
	PluginUpdateConfiguration() (bool, *rbac.Permission)
	RoleCreate() (bool, *rbac.Permission)
	RoleList() (bool, *rbac.Permission)
	RoleUpdateOrder() (bool, *rbac.Permission)
	RoleGet() (bool, *rbac.Permission)
	RoleUpdate() (bool, *rbac.Permission)
	RoleDelete() (bool, *rbac.Permission)
	AccessPassList() (bool, *rbac.Permission)
	AccessPassCreate() (bool, *rbac.Permission)
	AccessPassUpdate() (bool, *rbac.Permission)
	AccessPassDelete() (bool, *rbac.Permission)
	AccessPassRequest() (bool, *rbac.Permission)
	AccessPassRequestWithdraw() (bool, *rbac.Permission)
	AccessGrantSet() (bool, *rbac.Permission)
	AccessGrantRemove() (bool, *rbac.Permission)
	AccessGrantList() (bool, *rbac.Permission)
	AccessGrantHistory() (bool, *rbac.Permission)
	AuthProviderList() (bool, *rbac.Permission)
	AuthPasswordSignup() (bool, *rbac.Permission)
	AuthPasswordSignin() (bool, *rbac.Permission)
	AuthPasswordCreate() (bool, *rbac.Permission)
	AuthPasswordUpdate() (bool, *rbac.Permission)
	AuthPasswordReset() (bool, *rbac.Permission)
	AuthEmailPasswordSignup() (bool, *rbac.Permission)
	AuthEmailPasswordSignin() (bool, *rbac.Permission)
	AuthPasswordResetRequestEmail() (bool, *rbac.Permission)
	AuthEmailSignup() (bool, *rbac.Permission)
	AuthEmailSignin() (bool, *rbac.Permission)
	AuthEmailVerify() (bool, *rbac.Permission)
	AuthEmailVerifyResend() (bool, *rbac.Permission)
	OAuthProviderCallback() (bool, *rbac.Permission)
	OAuthJWKS() (bool, *rbac.Permission)
	OAuthDeviceAuthorisation() (bool, *rbac.Permission)
	OAuthDeviceConsent() (bool, *rbac.Permission)
	OAuthDeviceConsentSubmit() (bool, *rbac.Permission)
	OAuthAuthorise() (bool, *rbac.Permission)
	OAuthAuthoriseConsent() (bool, *rbac.Permission)
	OAuthAuthoriseConsentSubmit() (bool, *rbac.Permission)
	OAuthToken() (bool, *rbac.Permission)
	OAuthUserInfo() (bool, *rbac.Permission)
	OAuthRemoteCallback() (bool, *rbac.Permission)
	OAuthClientRegister() (bool, *rbac.Permission)
	WebAuthnRequestCredential() (bool, *rbac.Permission)
	WebAuthnMakeCredential() (bool, *rbac.Permission)
	WebAuthnGetAssertion() (bool, *rbac.Permission)
	WebAuthnMakeAssertion() (bool, *rbac.Permission)
	PhoneRequestCode() (bool, *rbac.Permission)
	PhoneSubmitCode() (bool, *rbac.Permission)
	AccessKeyList() (bool, *rbac.Permission)
	AccessKeyCreate() (bool, *rbac.Permission)
	AccessKeyDelete() (bool, *rbac.Permission)
	OAuthRefreshTokenList() (bool, *rbac.Permission)
	OAuthRefreshTokenDelete() (bool, *rbac.Permission)
	OAuthClientList() (bool, *rbac.Permission)
	OAuthClientCreate() (bool, *rbac.Permission)
	OAuthClientGet() (bool, *rbac.Permission)
	OAuthClientUpdate() (bool, *rbac.Permission)
	OAuthClientDelete() (bool, *rbac.Permission)
	AuthProviderLogout() (bool, *rbac.Permission)
	AccountManageCreate() (bool, *rbac.Permission)
	AccountGet() (bool, *rbac.Permission)
	AccountUpdate() (bool, *rbac.Permission)
	AccountDelete() (bool, *rbac.Permission)
	AccountView() (bool, *rbac.Permission)
	AccountManageUpdate() (bool, *rbac.Permission)
	AccountPasswordResetTokenGet() (bool, *rbac.Permission)
	AccountEmailPasswordReset() (bool, *rbac.Permission)
	AccountManageUpdateEmail() (bool, *rbac.Permission)
	AccountManageUpdateEmailVerifiedStatus() (bool, *rbac.Permission)
	AccountWarningList() (bool, *rbac.Permission)
	AccountWarningCreate() (bool, *rbac.Permission)
	AccountWarningUpdate() (bool, *rbac.Permission)
	AccountWarningDelete() (bool, *rbac.Permission)
	AccountModerationNoteList() (bool, *rbac.Permission)
	AccountModerationNoteCreate() (bool, *rbac.Permission)
	AccountModerationNoteDelete() (bool, *rbac.Permission)
	AccountAuthProviderList() (bool, *rbac.Permission)
	AccountAuthMethodDelete() (bool, *rbac.Permission)
	AccountEmailAdd() (bool, *rbac.Permission)
	AccountEmailRemove() (bool, *rbac.Permission)
	AccountPhoneGet() (bool, *rbac.Permission)
	AccountPhoneSet() (bool, *rbac.Permission)
	AccountPhoneRemove() (bool, *rbac.Permission)
	AccountSetAvatar() (bool, *rbac.Permission)
	AccountGetAvatar() (bool, *rbac.Permission)
	AccountAddRole() (bool, *rbac.Permission)
	AccountRemoveRole() (bool, *rbac.Permission)
	AccountRoleSetBadge() (bool, *rbac.Permission)
	AccountRoleRemoveBadge() (bool, *rbac.Permission)
	InvitationList() (bool, *rbac.Permission)
	InvitationCreate() (bool, *rbac.Permission)
	InvitationGet() (bool, *rbac.Permission)
	InvitationDelete() (bool, *rbac.Permission)
	NotificationList() (bool, *rbac.Permission)
	NotificationUpdateMany() (bool, *rbac.Permission)
	NotificationUpdate() (bool, *rbac.Permission)
	NotificationPushConfigGet() (bool, *rbac.Permission)
	NotificationPushSubscribe() (bool, *rbac.Permission)
	NotificationPushUnsubscribe() (bool, *rbac.Permission)
	NotificationPreferencesGet() (bool, *rbac.Permission)
	NotificationPreferencesUpdate() (bool, *rbac.Permission)
	ReportCreate() (bool, *rbac.Permission)
	ReportList() (bool, *rbac.Permission)
	ReportUpdate() (bool, *rbac.Permission)
	BugReportListOwn() (bool, *rbac.Permission)
	BugReportCreate() (bool, *rbac.Permission)
	AdminBugReportList() (bool, *rbac.Permission)
	AdminBugReportUpdate() (bool, *rbac.Permission)
	AdminBugReportDelete() (bool, *rbac.Permission)
	ProfileList() (bool, *rbac.Permission)
	ProfileStats() (bool, *rbac.Permission)
	ProfileGet() (bool, *rbac.Permission)
	ProfileFollowersGet() (bool, *rbac.Permission)
	ProfileFollowersAdd() (bool, *rbac.Permission)
	ProfileFollowersRemove() (bool, *rbac.Permission)
	ProfileFollowingGet() (bool, *rbac.Permission)
	CategoryCreate() (bool, *rbac.Permission)
	CategoryList() (bool, *rbac.Permission)
	CategoryGet() (bool, *rbac.Permission)
	CategoryUpdate() (bool, *rbac.Permission)
	CategoryDelete() (bool, *rbac.Permission)
	CategoryUpdatePosition() (bool, *rbac.Permission)
	TagList() (bool, *rbac.Permission)
	TagCreate() (bool, *rbac.Permission)
	TagGet() (bool, *rbac.Permission)
	TagDelete() (bool, *rbac.Permission)
	TagUpdate() (bool, *rbac.Permission)
	ThreadCreate() (bool, *rbac.Permission)
	ThreadList() (bool, *rbac.Permission)
	ThreadSuggestSemester() (bool, *rbac.Permission)
	ThreadSuggestTags() (bool, *rbac.Permission)
	ThreadSimilar() (bool, *rbac.Permission)
	ThreadRelated() (bool, *rbac.Permission)
	ThreadSummarise() (bool, *rbac.Permission)
	ThreadSummaryStream() (bool, *rbac.Permission)
	ThreadAttachmentSummaryGet() (bool, *rbac.Permission)
	ThreadGet() (bool, *rbac.Permission)
	ThreadUpdate() (bool, *rbac.Permission)
	ThreadDelete() (bool, *rbac.Permission)
	ReplyCreate() (bool, *rbac.Permission)
	PostUpdate() (bool, *rbac.Permission)
	PostDelete() (bool, *rbac.Permission)
	PostReactAdd() (bool, *rbac.Permission)
	PostReactRemove() (bool, *rbac.Permission)
	PostLocationGet() (bool, *rbac.Permission)
	AssetUpload() (bool, *rbac.Permission)
	AssetImport() (bool, *rbac.Permission)
	AssetGet() (bool, *rbac.Permission)
	LikePostGet() (bool, *rbac.Permission)
	LikePostAdd() (bool, *rbac.Permission)
	LikePostRemove() (bool, *rbac.Permission)
	LikeProfileGet() (bool, *rbac.Permission)
	CollectionCreate() (bool, *rbac.Permission)
	CollectionList() (bool, *rbac.Permission)
	CollectionGet() (bool, *rbac.Permission)
	CollectionUpdate() (bool, *rbac.Permission)
	CollectionDelete() (bool, *rbac.Permission)
	CollectionAddPost() (bool, *rbac.Permission)
	CollectionRemovePost() (bool, *rbac.Permission)
	CollectionAddNode() (bool, *rbac.Permission)
	CollectionRemoveNode() (bool, *rbac.Permission)
	NodeCreate() (bool, *rbac.Permission)
	NodeList() (bool, *rbac.Permission)
	NodeDraftList() (bool, *rbac.Permission)
	NodeGet() (bool, *rbac.Permission)
	NodeUpdate() (bool, *rbac.Permission)
	NodeDelete() (bool, *rbac.Permission)
	NodeGenerateTitle() (bool, *rbac.Permission)
	NodeGenerateTags() (bool, *rbac.Permission)
	NodeGenerateContent() (bool, *rbac.Permission)
	NodeListChildren() (bool, *rbac.Permission)
	NodeUpdateChildrenPropertySchema() (bool, *rbac.Permission)
	NodeUpdatePropertySchema() (bool, *rbac.Permission)
	NodeUpdateProperties() (bool, *rbac.Permission)
	NodeUpdateVisibility() (bool, *rbac.Permission)
	NodeVersionList() (bool, *rbac.Permission)
	NodeVersionCreate() (bool, *rbac.Permission)
	NodeVersionDraftGet() (bool, *rbac.Permission)
	NodeVersionDraftUpdate() (bool, *rbac.Permission)
	NodeVersionGet() (bool, *rbac.Permission)
	NodeVersionUpdate() (bool, *rbac.Permission)
	NodeVersionDelete() (bool, *rbac.Permission)
	NodeVersionUpdateStatus() (bool, *rbac.Permission)
	NodeAddAsset() (bool, *rbac.Permission)
	NodeRemoveAsset() (bool, *rbac.Permission)
	NodeAddNode() (bool, *rbac.Permission)
	NodeRemoveNode() (bool, *rbac.Permission)
	NodeUpdatePosition() (bool, *rbac.Permission)
	LinkCreate() (bool, *rbac.Permission)
	LinkList() (bool, *rbac.Permission)
	LinkGet() (bool, *rbac.Permission)
	DatagraphSearch() (bool, *rbac.Permission)
	DatagraphMatches() (bool, *rbac.Permission)
	EventList() (bool, *rbac.Permission)
	EventCreate() (bool, *rbac.Permission)
	EventGet() (bool, *rbac.Permission)
	EventUpdate() (bool, *rbac.Permission)
	EventDelete() (bool, *rbac.Permission)
	EventParticipantUpdate() (bool, *rbac.Permission)
	EventParticipantRemove() (bool, *rbac.Permission)
	ExamProtocolConfigGet() (bool, *rbac.Permission)
	ExamSurveyList() (bool, *rbac.Permission)
	ExamSurveyCreate() (bool, *rbac.Permission)
	ExamSurveyGet() (bool, *rbac.Permission)
	ExamSurveyUpdate() (bool, *rbac.Permission)
	ExamSurveyDelete() (bool, *rbac.Permission)
	ExamSurveyViewerUpdate() (bool, *rbac.Permission)
	ExamProtocolListSelf() (bool, *rbac.Permission)
	ExamProtocolSaveSelf() (bool, *rbac.Permission)
	ExamProtocolSubmitSelf() (bool, *rbac.Permission)
	ExamSurveyExaminerList() (bool, *rbac.Permission)
	ExamSurveyParticipantList() (bool, *rbac.Permission)
	ExamSurveyParticipantAdd() (bool, *rbac.Permission)
	ExamSurveyParticipantGet() (bool, *rbac.Permission)
	ExamSurveyParticipantUpdate() (bool, *rbac.Permission)
	ExamSurveyParticipantRemove() (bool, *rbac.Permission)
	ExamSurveyRemind() (bool, *rbac.Permission)
	ExamSurveyExport() (bool, *rbac.Permission)
	ListingList() (bool, *rbac.Permission)
	ListingCreate() (bool, *rbac.Permission)
	ListingGet() (bool, *rbac.Permission)
	ListingUpdate() (bool, *rbac.Permission)
	ListingDelete() (bool, *rbac.Permission)
	ListingRenew() (bool, *rbac.Permission)
	ListingOfferSubmit() (bool, *rbac.Permission)
	ListingContactGet() (bool, *rbac.Permission)
	ListingOfferList() (bool, *rbac.Permission)
	ListingFavouriteAdd() (bool, *rbac.Permission)
	ListingFavouriteRemove() (bool, *rbac.Permission)
	TrashList() (bool, *rbac.Permission)
	TrashRestore() (bool, *rbac.Permission)
	RobotsList() (bool, *rbac.Permission)
	RobotCreate() (bool, *rbac.Permission)
	RobotToolsList() (bool, *rbac.Permission)
	RobotChatSSE() (bool, *rbac.Permission)
	RobotProvidersList() (bool, *rbac.Permission)
	RobotProviderUpdate() (bool, *rbac.Permission)
	RobotProviderModelsRefresh() (bool, *rbac.Permission)
	RobotModelsList() (bool, *rbac.Permission)
	RobotWorkspaceProvidersList() (bool, *rbac.Permission)
	RobotWorkspacesList() (bool, *rbac.Permission)
	RobotWorkspaceCreate() (bool, *rbac.Permission)
	RobotWorkspaceGet() (bool, *rbac.Permission)
	RobotWorkspaceUpdate() (bool, *rbac.Permission)
	RobotWorkspaceDelete() (bool, *rbac.Permission)
	RobotWorkspaceInstancesList() (bool, *rbac.Permission)
	RobotWorkspaceInstanceGet() (bool, *rbac.Permission)
	RobotWorkspaceInstanceDelete() (bool, *rbac.Permission)
	RobotGet() (bool, *rbac.Permission)
	RobotUpdate() (bool, *rbac.Permission)
	RobotDelete() (bool, *rbac.Permission)
	RobotSessionsList() (bool, *rbac.Permission)
	RobotSessionGet() (bool, *rbac.Permission)
	RobotMCPServersList() (bool, *rbac.Permission)
	RobotMCPServerCreate() (bool, *rbac.Permission)
	RobotMCPServerProbe() (bool, *rbac.Permission)
	RobotMCPServerGet() (bool, *rbac.Permission)
	RobotMCPServerUpdate() (bool, *rbac.Permission)
	RobotMCPServerDelete() (bool, *rbac.Permission)
	RobotMCPServerRefresh() (bool, *rbac.Permission)
}

func GetOperationPermission(optable OperationPermissions, op string) (bool, *rbac.Permission) {
	switch op {
	case "GetVersion":
		return optable.GetVersion()
	case "GetSpec":
		return optable.GetSpec()
	case "GetDocs":
		return optable.GetDocs()
	case "GetSession":
		return optable.GetSession()
	case "GetInfo":
		return optable.GetInfo()
	case "IconGet":
		return optable.IconGet()
	case "IconUpload":
		return optable.IconUpload()
	case "BannerGet":
		return optable.BannerGet()
	case "BannerUpload":
		return optable.BannerUpload()
	case "SendBeacon":
		return optable.SendBeacon()
	case "PresenceHeartbeat":
		return optable.PresenceHeartbeat()
	case "PresenceMemberList":
		return optable.PresenceMemberList()
	case "AdminSettingsGet":
		return optable.AdminSettingsGet()
	case "AdminSettingsUpdate":
		return optable.AdminSettingsUpdate()
	case "AdminOCRStats":
		return optable.AdminOCRStats()
	case "AdminOCRAssetList":
		return optable.AdminOCRAssetList()
	case "AdminOCRAssetSkip":
		return optable.AdminOCRAssetSkip()
	case "AdminOCRReindex":
		return optable.AdminOCRReindex()
	case "AdminGenerateTagMeanings":
		return optable.AdminGenerateTagMeanings()
	case "AdminTagBackfillStatus":
		return optable.AdminTagBackfillStatus()
	case "AdminTagBackfillStart":
		return optable.AdminTagBackfillStart()
	case "AdminTagBackfillCancel":
		return optable.AdminTagBackfillCancel()
	case "AdminTagBackfillApply":
		return optable.AdminTagBackfillApply()
	case "AdminSemesterBackfillStatus":
		return optable.AdminSemesterBackfillStatus()
	case "AdminSemesterBackfillStart":
		return optable.AdminSemesterBackfillStart()
	case "AdminSemesterBackfillCancel":
		return optable.AdminSemesterBackfillCancel()
	case "AdminSemesterBackfillApply":
		return optable.AdminSemesterBackfillApply()
	case "AdminStatistics":
		return optable.AdminStatistics()
	case "AdminStatisticsCollectionGet":
		return optable.AdminStatisticsCollectionGet()
	case "AdminStatisticsCollectionDelete":
		return optable.AdminStatisticsCollectionDelete()
	case "AdminStatisticsReport":
		return optable.AdminStatisticsReport()
	case "AdminStatisticsLive":
		return optable.AdminStatisticsLive()
	case "AdminStatisticsSearches":
		return optable.AdminStatisticsSearches()
	case "AdminStatisticsPages":
		return optable.AdminStatisticsPages()
	case "AdminStatisticsFiles":
		return optable.AdminStatisticsFiles()
	case "AdminStatisticsMarket":
		return optable.AdminStatisticsMarket()
	case "AdminStatisticsMembers":
		return optable.AdminStatisticsMembers()
	case "AdminStatisticsDiscussions":
		return optable.AdminStatisticsDiscussions()
	case "AdminStatisticsMarkerList":
		return optable.AdminStatisticsMarkerList()
	case "AdminStatisticsMarkerCreate":
		return optable.AdminStatisticsMarkerCreate()
	case "AdminStatisticsMarkerDelete":
		return optable.AdminStatisticsMarkerDelete()
	case "AdminStatisticsExams":
		return optable.AdminStatisticsExams()
	case "AdminStatisticsModeration":
		return optable.AdminStatisticsModeration()
	case "AdminStatisticsTechnology":
		return optable.AdminStatisticsTechnology()
	case "AdminStatisticsSubjectFind":
		return optable.AdminStatisticsSubjectFind()
	case "AdminStatisticsSubject":
		return optable.AdminStatisticsSubject()
	case "AdminStatisticsViewList":
		return optable.AdminStatisticsViewList()
	case "AdminStatisticsViewCreate":
		return optable.AdminStatisticsViewCreate()
	case "AdminStatisticsViewDelete":
		return optable.AdminStatisticsViewDelete()
	case "AdminStatisticsWatch":
		return optable.AdminStatisticsWatch()
	case "AdminStatisticsGoalCreate":
		return optable.AdminStatisticsGoalCreate()
	case "AdminStatisticsGoalUpdate":
		return optable.AdminStatisticsGoalUpdate()
	case "AdminStatisticsGoalDelete":
		return optable.AdminStatisticsGoalDelete()
	case "AdminStatisticsAlertCreate":
		return optable.AdminStatisticsAlertCreate()
	case "AdminStatisticsAlertUpdate":
		return optable.AdminStatisticsAlertUpdate()
	case "AdminStatisticsAlertDelete":
		return optable.AdminStatisticsAlertDelete()
	case "AdminStatisticsSubscriptionGet":
		return optable.AdminStatisticsSubscriptionGet()
	case "AdminStatisticsSubscriptionUpdate":
		return optable.AdminStatisticsSubscriptionUpdate()
	case "AdminStatisticsWeek":
		return optable.AdminStatisticsWeek()
	case "AdminStatisticsWeekSend":
		return optable.AdminStatisticsWeekSend()
	case "AdminServerMetrics":
		return optable.AdminServerMetrics()
	case "AdminServerServices":
		return optable.AdminServerServices()
	case "AdminStorageGet":
		return optable.AdminStorageGet()
	case "AdminStorageUpdate":
		return optable.AdminStorageUpdate()
	case "AdminServerErrorList":
		return optable.AdminServerErrorList()
	case "AdminServerErrorResolveAll":
		return optable.AdminServerErrorResolveAll()
	case "AdminServerErrorUpdate":
		return optable.AdminServerErrorUpdate()
	case "AdminServerErrorDelete":
		return optable.AdminServerErrorDelete()
	case "AdminDriveFolderList":
		return optable.AdminDriveFolderList()
	case "AdminDriveFolderCreate":
		return optable.AdminDriveFolderCreate()
	case "AdminDriveFolderUpdate":
		return optable.AdminDriveFolderUpdate()
	case "AdminDriveFolderDelete":
		return optable.AdminDriveFolderDelete()
	case "AdminDriveCredentialsGet":
		return optable.AdminDriveCredentialsGet()
	case "AdminDriveCredentialsUpload":
		return optable.AdminDriveCredentialsUpload()
	case "AdminDriveCredentialsDelete":
		return optable.AdminDriveCredentialsDelete()
	case "DriveFolderList":
		return optable.DriveFolderList()
	case "DriveFolderContents":
		return optable.DriveFolderContents()
	case "DriveFileDownload":
		return optable.DriveFileDownload()
	case "AccountList":
		return optable.AccountList()
	case "AuditEventList":
		return optable.AuditEventList()
	case "EmailQueueList":
		return optable.EmailQueueList()
	case "EmailQueueRetry":
		return optable.EmailQueueRetry()
	case "AuditEventGet":
		return optable.AuditEventGet()
	case "ModerationActionCreate":
		return optable.ModerationActionCreate()
	case "AdminAccountBanCreate":
		return optable.AdminAccountBanCreate()
	case "AdminAccountBanRemove":
		return optable.AdminAccountBanRemove()
	case "AdminAccountDelete":
		return optable.AdminAccountDelete()
	case "AdminAccessKeyList":
		return optable.AdminAccessKeyList()
	case "AdminAccessKeyDelete":
		return optable.AdminAccessKeyDelete()
	case "AdminOAuthClientList":
		return optable.AdminOAuthClientList()
	case "AdminOAuthClientCreate":
		return optable.AdminOAuthClientCreate()
	case "AdminOAuthClientGet":
		return optable.AdminOAuthClientGet()
	case "AdminOAuthClientUpdate":
		return optable.AdminOAuthClientUpdate()
	case "AdminOAuthClientDelete":
		return optable.AdminOAuthClientDelete()
	case "AdminOAuthDeviceAuthorisationList":
		return optable.AdminOAuthDeviceAuthorisationList()
	case "AdminOAuthRefreshTokenList":
		return optable.AdminOAuthRefreshTokenList()
	case "AdminOAuthRefreshTokenDelete":
		return optable.AdminOAuthRefreshTokenDelete()
	case "OAuthRemoteDiscover":
		return optable.OAuthRemoteDiscover()
	case "OAuthRemoteConnectionList":
		return optable.OAuthRemoteConnectionList()
	case "OAuthRemoteConnectionCreate":
		return optable.OAuthRemoteConnectionCreate()
	case "OAuthRemoteConnectionAuthorize":
		return optable.OAuthRemoteConnectionAuthorize()
	case "PluginList":
		return optable.PluginList()
	case "PluginAdd":
		return optable.PluginAdd()
	case "PluginGet":
		return optable.PluginGet()
	case "PluginDelete":
		return optable.PluginDelete()
	case "PluginSetActiveState":
		return optable.PluginSetActiveState()
	case "PluginGetLogs":
		return optable.PluginGetLogs()
	case "PluginCycleToken":
		return optable.PluginCycleToken()
	case "PluginUpdateManifest":
		return optable.PluginUpdateManifest()
	case "PluginDownloadPackage":
		return optable.PluginDownloadPackage()
	case "PluginUpdatePackage":
		return optable.PluginUpdatePackage()
	case "PluginGetConfigurationSchema":
		return optable.PluginGetConfigurationSchema()
	case "PluginGetConfiguration":
		return optable.PluginGetConfiguration()
	case "PluginUpdateConfiguration":
		return optable.PluginUpdateConfiguration()
	case "RoleCreate":
		return optable.RoleCreate()
	case "RoleList":
		return optable.RoleList()
	case "RoleUpdateOrder":
		return optable.RoleUpdateOrder()
	case "RoleGet":
		return optable.RoleGet()
	case "RoleUpdate":
		return optable.RoleUpdate()
	case "RoleDelete":
		return optable.RoleDelete()
	case "AccessPassList":
		return optable.AccessPassList()
	case "AccessPassCreate":
		return optable.AccessPassCreate()
	case "AccessPassUpdate":
		return optable.AccessPassUpdate()
	case "AccessPassDelete":
		return optable.AccessPassDelete()
	case "AccessPassRequest":
		return optable.AccessPassRequest()
	case "AccessPassRequestWithdraw":
		return optable.AccessPassRequestWithdraw()
	case "AccessGrantSet":
		return optable.AccessGrantSet()
	case "AccessGrantRemove":
		return optable.AccessGrantRemove()
	case "AccessGrantList":
		return optable.AccessGrantList()
	case "AccessGrantHistory":
		return optable.AccessGrantHistory()
	case "AuthProviderList":
		return optable.AuthProviderList()
	case "AuthPasswordSignup":
		return optable.AuthPasswordSignup()
	case "AuthPasswordSignin":
		return optable.AuthPasswordSignin()
	case "AuthPasswordCreate":
		return optable.AuthPasswordCreate()
	case "AuthPasswordUpdate":
		return optable.AuthPasswordUpdate()
	case "AuthPasswordReset":
		return optable.AuthPasswordReset()
	case "AuthEmailPasswordSignup":
		return optable.AuthEmailPasswordSignup()
	case "AuthEmailPasswordSignin":
		return optable.AuthEmailPasswordSignin()
	case "AuthPasswordResetRequestEmail":
		return optable.AuthPasswordResetRequestEmail()
	case "AuthEmailSignup":
		return optable.AuthEmailSignup()
	case "AuthEmailSignin":
		return optable.AuthEmailSignin()
	case "AuthEmailVerify":
		return optable.AuthEmailVerify()
	case "AuthEmailVerifyResend":
		return optable.AuthEmailVerifyResend()
	case "OAuthProviderCallback":
		return optable.OAuthProviderCallback()
	case "OAuthJWKS":
		return optable.OAuthJWKS()
	case "OAuthDeviceAuthorisation":
		return optable.OAuthDeviceAuthorisation()
	case "OAuthDeviceConsent":
		return optable.OAuthDeviceConsent()
	case "OAuthDeviceConsentSubmit":
		return optable.OAuthDeviceConsentSubmit()
	case "OAuthAuthorise":
		return optable.OAuthAuthorise()
	case "OAuthAuthoriseConsent":
		return optable.OAuthAuthoriseConsent()
	case "OAuthAuthoriseConsentSubmit":
		return optable.OAuthAuthoriseConsentSubmit()
	case "OAuthToken":
		return optable.OAuthToken()
	case "OAuthUserInfo":
		return optable.OAuthUserInfo()
	case "OAuthRemoteCallback":
		return optable.OAuthRemoteCallback()
	case "OAuthClientRegister":
		return optable.OAuthClientRegister()
	case "WebAuthnRequestCredential":
		return optable.WebAuthnRequestCredential()
	case "WebAuthnMakeCredential":
		return optable.WebAuthnMakeCredential()
	case "WebAuthnGetAssertion":
		return optable.WebAuthnGetAssertion()
	case "WebAuthnMakeAssertion":
		return optable.WebAuthnMakeAssertion()
	case "PhoneRequestCode":
		return optable.PhoneRequestCode()
	case "PhoneSubmitCode":
		return optable.PhoneSubmitCode()
	case "AccessKeyList":
		return optable.AccessKeyList()
	case "AccessKeyCreate":
		return optable.AccessKeyCreate()
	case "AccessKeyDelete":
		return optable.AccessKeyDelete()
	case "OAuthRefreshTokenList":
		return optable.OAuthRefreshTokenList()
	case "OAuthRefreshTokenDelete":
		return optable.OAuthRefreshTokenDelete()
	case "OAuthClientList":
		return optable.OAuthClientList()
	case "OAuthClientCreate":
		return optable.OAuthClientCreate()
	case "OAuthClientGet":
		return optable.OAuthClientGet()
	case "OAuthClientUpdate":
		return optable.OAuthClientUpdate()
	case "OAuthClientDelete":
		return optable.OAuthClientDelete()
	case "AuthProviderLogout":
		return optable.AuthProviderLogout()
	case "AccountManageCreate":
		return optable.AccountManageCreate()
	case "AccountGet":
		return optable.AccountGet()
	case "AccountUpdate":
		return optable.AccountUpdate()
	case "AccountDelete":
		return optable.AccountDelete()
	case "AccountView":
		return optable.AccountView()
	case "AccountManageUpdate":
		return optable.AccountManageUpdate()
	case "AccountPasswordResetTokenGet":
		return optable.AccountPasswordResetTokenGet()
	case "AccountEmailPasswordReset":
		return optable.AccountEmailPasswordReset()
	case "AccountManageUpdateEmail":
		return optable.AccountManageUpdateEmail()
	case "AccountManageUpdateEmailVerifiedStatus":
		return optable.AccountManageUpdateEmailVerifiedStatus()
	case "AccountWarningList":
		return optable.AccountWarningList()
	case "AccountWarningCreate":
		return optable.AccountWarningCreate()
	case "AccountWarningUpdate":
		return optable.AccountWarningUpdate()
	case "AccountWarningDelete":
		return optable.AccountWarningDelete()
	case "AccountModerationNoteList":
		return optable.AccountModerationNoteList()
	case "AccountModerationNoteCreate":
		return optable.AccountModerationNoteCreate()
	case "AccountModerationNoteDelete":
		return optable.AccountModerationNoteDelete()
	case "AccountAuthProviderList":
		return optable.AccountAuthProviderList()
	case "AccountAuthMethodDelete":
		return optable.AccountAuthMethodDelete()
	case "AccountEmailAdd":
		return optable.AccountEmailAdd()
	case "AccountEmailRemove":
		return optable.AccountEmailRemove()
	case "AccountPhoneGet":
		return optable.AccountPhoneGet()
	case "AccountPhoneSet":
		return optable.AccountPhoneSet()
	case "AccountPhoneRemove":
		return optable.AccountPhoneRemove()
	case "AccountSetAvatar":
		return optable.AccountSetAvatar()
	case "AccountGetAvatar":
		return optable.AccountGetAvatar()
	case "AccountAddRole":
		return optable.AccountAddRole()
	case "AccountRemoveRole":
		return optable.AccountRemoveRole()
	case "AccountRoleSetBadge":
		return optable.AccountRoleSetBadge()
	case "AccountRoleRemoveBadge":
		return optable.AccountRoleRemoveBadge()
	case "InvitationList":
		return optable.InvitationList()
	case "InvitationCreate":
		return optable.InvitationCreate()
	case "InvitationGet":
		return optable.InvitationGet()
	case "InvitationDelete":
		return optable.InvitationDelete()
	case "NotificationList":
		return optable.NotificationList()
	case "NotificationUpdateMany":
		return optable.NotificationUpdateMany()
	case "NotificationUpdate":
		return optable.NotificationUpdate()
	case "NotificationPushConfigGet":
		return optable.NotificationPushConfigGet()
	case "NotificationPushSubscribe":
		return optable.NotificationPushSubscribe()
	case "NotificationPushUnsubscribe":
		return optable.NotificationPushUnsubscribe()
	case "NotificationPreferencesGet":
		return optable.NotificationPreferencesGet()
	case "NotificationPreferencesUpdate":
		return optable.NotificationPreferencesUpdate()
	case "ReportCreate":
		return optable.ReportCreate()
	case "ReportList":
		return optable.ReportList()
	case "ReportUpdate":
		return optable.ReportUpdate()
	case "BugReportListOwn":
		return optable.BugReportListOwn()
	case "BugReportCreate":
		return optable.BugReportCreate()
	case "AdminBugReportList":
		return optable.AdminBugReportList()
	case "AdminBugReportUpdate":
		return optable.AdminBugReportUpdate()
	case "AdminBugReportDelete":
		return optable.AdminBugReportDelete()
	case "ProfileList":
		return optable.ProfileList()
	case "ProfileStats":
		return optable.ProfileStats()
	case "ProfileGet":
		return optable.ProfileGet()
	case "ProfileFollowersGet":
		return optable.ProfileFollowersGet()
	case "ProfileFollowersAdd":
		return optable.ProfileFollowersAdd()
	case "ProfileFollowersRemove":
		return optable.ProfileFollowersRemove()
	case "ProfileFollowingGet":
		return optable.ProfileFollowingGet()
	case "CategoryCreate":
		return optable.CategoryCreate()
	case "CategoryList":
		return optable.CategoryList()
	case "CategoryGet":
		return optable.CategoryGet()
	case "CategoryUpdate":
		return optable.CategoryUpdate()
	case "CategoryDelete":
		return optable.CategoryDelete()
	case "CategoryUpdatePosition":
		return optable.CategoryUpdatePosition()
	case "TagList":
		return optable.TagList()
	case "TagCreate":
		return optable.TagCreate()
	case "TagGet":
		return optable.TagGet()
	case "TagDelete":
		return optable.TagDelete()
	case "TagUpdate":
		return optable.TagUpdate()
	case "ThreadCreate":
		return optable.ThreadCreate()
	case "ThreadList":
		return optable.ThreadList()
	case "ThreadSuggestSemester":
		return optable.ThreadSuggestSemester()
	case "ThreadSuggestTags":
		return optable.ThreadSuggestTags()
	case "ThreadSimilar":
		return optable.ThreadSimilar()
	case "ThreadRelated":
		return optable.ThreadRelated()
	case "ThreadSummarise":
		return optable.ThreadSummarise()
	case "ThreadSummaryStream":
		return optable.ThreadSummaryStream()
	case "ThreadAttachmentSummaryGet":
		return optable.ThreadAttachmentSummaryGet()
	case "ThreadGet":
		return optable.ThreadGet()
	case "ThreadUpdate":
		return optable.ThreadUpdate()
	case "ThreadDelete":
		return optable.ThreadDelete()
	case "ReplyCreate":
		return optable.ReplyCreate()
	case "PostUpdate":
		return optable.PostUpdate()
	case "PostDelete":
		return optable.PostDelete()
	case "PostReactAdd":
		return optable.PostReactAdd()
	case "PostReactRemove":
		return optable.PostReactRemove()
	case "PostLocationGet":
		return optable.PostLocationGet()
	case "AssetUpload":
		return optable.AssetUpload()
	case "AssetImport":
		return optable.AssetImport()
	case "AssetGet":
		return optable.AssetGet()
	case "LikePostGet":
		return optable.LikePostGet()
	case "LikePostAdd":
		return optable.LikePostAdd()
	case "LikePostRemove":
		return optable.LikePostRemove()
	case "LikeProfileGet":
		return optable.LikeProfileGet()
	case "CollectionCreate":
		return optable.CollectionCreate()
	case "CollectionList":
		return optable.CollectionList()
	case "CollectionGet":
		return optable.CollectionGet()
	case "CollectionUpdate":
		return optable.CollectionUpdate()
	case "CollectionDelete":
		return optable.CollectionDelete()
	case "CollectionAddPost":
		return optable.CollectionAddPost()
	case "CollectionRemovePost":
		return optable.CollectionRemovePost()
	case "CollectionAddNode":
		return optable.CollectionAddNode()
	case "CollectionRemoveNode":
		return optable.CollectionRemoveNode()
	case "NodeCreate":
		return optable.NodeCreate()
	case "NodeList":
		return optable.NodeList()
	case "NodeDraftList":
		return optable.NodeDraftList()
	case "NodeGet":
		return optable.NodeGet()
	case "NodeUpdate":
		return optable.NodeUpdate()
	case "NodeDelete":
		return optable.NodeDelete()
	case "NodeGenerateTitle":
		return optable.NodeGenerateTitle()
	case "NodeGenerateTags":
		return optable.NodeGenerateTags()
	case "NodeGenerateContent":
		return optable.NodeGenerateContent()
	case "NodeListChildren":
		return optable.NodeListChildren()
	case "NodeUpdateChildrenPropertySchema":
		return optable.NodeUpdateChildrenPropertySchema()
	case "NodeUpdatePropertySchema":
		return optable.NodeUpdatePropertySchema()
	case "NodeUpdateProperties":
		return optable.NodeUpdateProperties()
	case "NodeUpdateVisibility":
		return optable.NodeUpdateVisibility()
	case "NodeVersionList":
		return optable.NodeVersionList()
	case "NodeVersionCreate":
		return optable.NodeVersionCreate()
	case "NodeVersionDraftGet":
		return optable.NodeVersionDraftGet()
	case "NodeVersionDraftUpdate":
		return optable.NodeVersionDraftUpdate()
	case "NodeVersionGet":
		return optable.NodeVersionGet()
	case "NodeVersionUpdate":
		return optable.NodeVersionUpdate()
	case "NodeVersionDelete":
		return optable.NodeVersionDelete()
	case "NodeVersionUpdateStatus":
		return optable.NodeVersionUpdateStatus()
	case "NodeAddAsset":
		return optable.NodeAddAsset()
	case "NodeRemoveAsset":
		return optable.NodeRemoveAsset()
	case "NodeAddNode":
		return optable.NodeAddNode()
	case "NodeRemoveNode":
		return optable.NodeRemoveNode()
	case "NodeUpdatePosition":
		return optable.NodeUpdatePosition()
	case "LinkCreate":
		return optable.LinkCreate()
	case "LinkList":
		return optable.LinkList()
	case "LinkGet":
		return optable.LinkGet()
	case "DatagraphSearch":
		return optable.DatagraphSearch()
	case "DatagraphMatches":
		return optable.DatagraphMatches()
	case "EventList":
		return optable.EventList()
	case "EventCreate":
		return optable.EventCreate()
	case "EventGet":
		return optable.EventGet()
	case "EventUpdate":
		return optable.EventUpdate()
	case "EventDelete":
		return optable.EventDelete()
	case "EventParticipantUpdate":
		return optable.EventParticipantUpdate()
	case "EventParticipantRemove":
		return optable.EventParticipantRemove()
	case "ExamProtocolConfigGet":
		return optable.ExamProtocolConfigGet()
	case "ExamSurveyList":
		return optable.ExamSurveyList()
	case "ExamSurveyCreate":
		return optable.ExamSurveyCreate()
	case "ExamSurveyGet":
		return optable.ExamSurveyGet()
	case "ExamSurveyUpdate":
		return optable.ExamSurveyUpdate()
	case "ExamSurveyDelete":
		return optable.ExamSurveyDelete()
	case "ExamSurveyViewerUpdate":
		return optable.ExamSurveyViewerUpdate()
	case "ExamProtocolListSelf":
		return optable.ExamProtocolListSelf()
	case "ExamProtocolSaveSelf":
		return optable.ExamProtocolSaveSelf()
	case "ExamProtocolSubmitSelf":
		return optable.ExamProtocolSubmitSelf()
	case "ExamSurveyExaminerList":
		return optable.ExamSurveyExaminerList()
	case "ExamSurveyParticipantList":
		return optable.ExamSurveyParticipantList()
	case "ExamSurveyParticipantAdd":
		return optable.ExamSurveyParticipantAdd()
	case "ExamSurveyParticipantGet":
		return optable.ExamSurveyParticipantGet()
	case "ExamSurveyParticipantUpdate":
		return optable.ExamSurveyParticipantUpdate()
	case "ExamSurveyParticipantRemove":
		return optable.ExamSurveyParticipantRemove()
	case "ExamSurveyRemind":
		return optable.ExamSurveyRemind()
	case "ExamSurveyExport":
		return optable.ExamSurveyExport()
	case "ListingList":
		return optable.ListingList()
	case "ListingCreate":
		return optable.ListingCreate()
	case "ListingGet":
		return optable.ListingGet()
	case "ListingUpdate":
		return optable.ListingUpdate()
	case "ListingDelete":
		return optable.ListingDelete()
	case "ListingRenew":
		return optable.ListingRenew()
	case "ListingOfferSubmit":
		return optable.ListingOfferSubmit()
	case "ListingContactGet":
		return optable.ListingContactGet()
	case "ListingOfferList":
		return optable.ListingOfferList()
	case "ListingFavouriteAdd":
		return optable.ListingFavouriteAdd()
	case "ListingFavouriteRemove":
		return optable.ListingFavouriteRemove()
	case "TrashList":
		return optable.TrashList()
	case "TrashRestore":
		return optable.TrashRestore()
	case "RobotsList":
		return optable.RobotsList()
	case "RobotCreate":
		return optable.RobotCreate()
	case "RobotToolsList":
		return optable.RobotToolsList()
	case "RobotChatSSE":
		return optable.RobotChatSSE()
	case "RobotProvidersList":
		return optable.RobotProvidersList()
	case "RobotProviderUpdate":
		return optable.RobotProviderUpdate()
	case "RobotProviderModelsRefresh":
		return optable.RobotProviderModelsRefresh()
	case "RobotModelsList":
		return optable.RobotModelsList()
	case "RobotWorkspaceProvidersList":
		return optable.RobotWorkspaceProvidersList()
	case "RobotWorkspacesList":
		return optable.RobotWorkspacesList()
	case "RobotWorkspaceCreate":
		return optable.RobotWorkspaceCreate()
	case "RobotWorkspaceGet":
		return optable.RobotWorkspaceGet()
	case "RobotWorkspaceUpdate":
		return optable.RobotWorkspaceUpdate()
	case "RobotWorkspaceDelete":
		return optable.RobotWorkspaceDelete()
	case "RobotWorkspaceInstancesList":
		return optable.RobotWorkspaceInstancesList()
	case "RobotWorkspaceInstanceGet":
		return optable.RobotWorkspaceInstanceGet()
	case "RobotWorkspaceInstanceDelete":
		return optable.RobotWorkspaceInstanceDelete()
	case "RobotGet":
		return optable.RobotGet()
	case "RobotUpdate":
		return optable.RobotUpdate()
	case "RobotDelete":
		return optable.RobotDelete()
	case "RobotSessionsList":
		return optable.RobotSessionsList()
	case "RobotSessionGet":
		return optable.RobotSessionGet()
	case "RobotMCPServersList":
		return optable.RobotMCPServersList()
	case "RobotMCPServerCreate":
		return optable.RobotMCPServerCreate()
	case "RobotMCPServerProbe":
		return optable.RobotMCPServerProbe()
	case "RobotMCPServerGet":
		return optable.RobotMCPServerGet()
	case "RobotMCPServerUpdate":
		return optable.RobotMCPServerUpdate()
	case "RobotMCPServerDelete":
		return optable.RobotMCPServerDelete()
	case "RobotMCPServerRefresh":
		return optable.RobotMCPServerRefresh()
	default:
		panic("unknown operation, must re-run rbacgen")
	}
}

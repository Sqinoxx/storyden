// Package config contains all environment variable based configuration.
// THIS FILE IS GENERATED. DO NOT EDIT MANUALLY.
// To edit configuration variables, edit the config.yaml file and run codegen.
package config

import (
	"log/slog"
	"net/url"
	"time"
)

// Config represents environment variable configuration parameters

type Config struct {

	// -
	// General
	// -

	/*
	   Can be set to either:

	   - `debug`
	   - `info`
	   - `warn`
	   - `error`
	*/
	LogLevel slog.Level `default:"info" envconfig:"LOG_LEVEL"`
	// Identifies the running release. The Docker image sets it when it was built with the `BUILD_NUMBER` argument. Every new value is marked in the charts of the admin statistics.
	BuildNumber string `envconfig:"BUILD_NUMBER"`
	/*
	   Can be set to either:

	   - `(not set)` (default) somewhat human readable "logfmt" format logs for simple setups
	   - `dev` for developer-friendly logs, with colours and attributes on separate lines for readability
	   - `json` for machine-readable logs, mainly for log aggregators, etc.
	*/
	LogFormat string `envconfig:"LOG_FORMAT"`
	/*
	   Determines whether or not the backend service will also start the frontend Node.js process. When empty, it will not

	   When a path is provided, Storyden will execute `node <path>` to start the frontend process. This is used by the fullstack Docker image to start the frontend process in the same container as the backend.
	*/
	RunFrontend string `default:"" envconfig:"RUN_FRONTEND"`
	/*
	   Used in conjunction with `RUN_FRONTEND`. This is the address that the frontend will be available at. This is used by the fullstack Docker image to proxy requests that don't match any `/api` or other routes to the frontend process.

	   In the default `fullstack` image, this is set to `http://localhost:3000` which is the default port for the Next.js process.
	*/
	FrontendProxy url.URL `default:"" envconfig:"PROXY_FRONTEND_ADDRESS"`
	/*
	   Comma or newline separated list of CIDR ranges (or plain IPs) that are allowed as direct source addresses for SSR-origin API requests (`X-Storyden-SSR: 1`) when resolving `X-Forwarded-For` in `xff_trusted_proxies` mode.

	   This is useful when your frontend SSR process runs outside the backend host and therefore SSR API calls do not originate from loopback.

	   Storyden also derives trusted SSR source addresses from `PROXY_FRONTEND_ADDRESS` when possible:
	   - `localhost` trusts both `127.0.0.1/32` and `::1/128`
	   - literal IP hosts are trusted automatically
	*/
	SSRTrustedSourceCIDRs string `default:"" envconfig:"SSR_TRUSTED_SOURCE_CIDRS"`

	// -
	// Development tools
	// -

	/*
	   Simulates slow requests.

	   This will add a random delay between zero and this value to all requests. This is useful for testing how the client handles slow responses.
	*/
	DevChaosSlowMode time.Duration `envconfig:"DEV_CHAOS_SLOW_MODE"`
	/*
	   Simulates slow message delivery in the internal message queue.

	   This will add a random delay between zero and this value to all messages in the internal message queue. This is useful for testing how the client handles delayed message processing.
	*/
	DevChaosSlowModeQueue time.Duration `envconfig:"DEV_CHAOS_SLOW_MODE_QUEUE"`
	/*
	   A value between 0 and 1 which simulates failed requests.

	   This will add a random failure to all requests. This is useful for testing how the client handles "internal server error" responses.
	*/
	DevChaosFailRate float64 `envconfig:"DEV_CHAOS_FAIL_RATE"`

	// -
	// Core configuration
	// -

	/*
	   The database URL to connect to. This can be a SQLite, PostgreSQL, or CockroachDB URL.

	   The accepted schemes for this URL are:
	   - `sqlite://` or `sqlite3://` for SQLite or Litestream.
	   - `postgres://` or `postgresql://` for PostgreSQL, CockroachDB and any other PostgreSQL-compatible database
	   - `libsql://` for Turso/libSQL.
	     - Remote Turso example: `libsql://your-db.turso.io?authToken=...`
	     - Local file-backed libSQL example: `libsql://./relative/path` or `libsql:///absolute/path`
	*/
	DatabaseURL string `default:"sqlite://data/data.db?_pragma=foreign_keys(1)" envconfig:"DATABASE_URL"`
	/*
	   The interface on which the API service will for HTTP requests.

	   Typically, in a containerised environment, this should be all interfaces (`0.0.0.0`.)
	*/
	ListenAddr string `default:"0.0.0.0:8000" envconfig:"LISTEN_ADDR"`
	/*
	   The address at which the web frontend will be hosted.

	   This must be set to the public URL that users of the instance will access the frontend client. It is used to determine things such as cookie domain attributes, CORS policy, WebAuthn attributes and other necessary settings. The scheme may be used by some internal components to determine whether the instance is running in a secure context or not.

	   This is by default `http://localhost:3000` when running locally, or when deploying to production, `https://<your-domain>`.
	*/
	PublicWebAddress url.URL `default:"http://localhost:3000" envconfig:"PUBLIC_WEB_ADDRESS"`
	/*
	   The address at which the public API will be accessible.

	   This is also used for things such as cookies, CORS, etc.

	   Please note that both the public API address and public web address must share the same root domain name as Storyden cookies are configured to be issued under this assumption. It also makes a lot of cross-origin and cookie configurations easier to make secure.
	*/
	PublicAPIAddress url.URL `default:"http://localhost:8000" envconfig:"PUBLIC_API_ADDRESS"`
	/*
	   Additional browser origins permitted to make credentialed cross-origin requests.

	   The public web and API addresses are always trusted. Set this only when other first-party frontends (such as a separate marketing site or admin console) must call the API from the browser with cookies. Each entry is an origin (`scheme://host[:port]`), comma-separated. Arbitrary third-party origins must not be added here; programmatic clients should authenticate with bearer tokens, which do not depend on CORS credentials.
	*/
	CORSAllowedOrigins []string `envconfig:"CORS_ALLOWED_ORIGINS"`

	// -
	// Rate limiting
	// -

	/*
	   Maximum number of "units" allowed within the sliding window defined by `RATE_LIMIT_PERIOD`.

	   Most incoming requests will consume `1` unit for authenticated users, and `RATE_LIMIT_GUEST_COST`
	   units for unauthenticated (guest) visitors.

	   Certain endpoints are more expensive by default, such as those that trigger password resets, sending emails, etc.

	   You can also configure custom overrides in the System Settings screen. However, you cannot configure custom overrides via environment variables.
	*/
	RateLimit int `default:"5000" envconfig:"RATE_LIMIT"`
	/*
	   Sliding window duration used to enforce `RATE_LIMIT`.

	   On each request, Storyden considers the total number of units consumed in the last
	   `RATE_LIMIT_PERIOD` (not aligned to the hour/minute boundary).
	*/
	RateLimitPeriod time.Duration `default:"1h" envconfig:"RATE_LIMIT_PERIOD"`
	/*
	   Bucket size (granularity) used to approximate the sliding window.

	   Requests are counted into discrete time buckets of this size (e.g. 1 minute). When
	   checking the limit, Storyden sums all buckets whose timestamps fall within the last
	   `RATE_LIMIT_PERIOD` and discards older buckets.

	   Smaller buckets = more accurate sliding-window behaviour but more storage/CPU overhead.
	   Larger buckets = cheaper but "chunkier" enforcement.

	   Rule of thumb: set this to ~1/60 of `RATE_LIMIT_PERIOD` (e.g. 1m buckets for a 1h period).
	*/
	RateLimitBucket time.Duration `default:"1m" envconfig:"RATE_LIMIT_BUCKET"`
	/*
	   Cost multiplier applied to unauthenticated (guest) requests.

	   Example: if set to 5, each guest request consumes 5 units from the same `RATE_LIMIT`
	   budget, effectively allowing guests ~1/5th the throughput of authenticated users.
	*/
	RateLimitGuestCost int `default:"1" envconfig:"RATE_LIMIT_GUEST_COST"`
	/*
	   Number of failed password logins against the same email address or handle before
	   that credential is locked out, independent of the per-IP `RATE_LIMIT`.

	   Can also be changed at runtime in the System Settings screen.
	*/
	LoginMaxAttempts int `default:"5" envconfig:"LOGIN_MAX_ATTEMPTS"`
	/*
	   How long a credential stays locked out after its last failed login once
	   `LOGIN_MAX_ATTEMPTS` is reached. Failed attempts are also forgotten after this long
	   without a new one.

	   Can also be changed at runtime in the System Settings screen.
	*/
	LoginLockoutDuration time.Duration `default:"15m" envconfig:"LOGIN_LOCKOUT_DURATION"`

	// -
	// Telemetry and monitoring
	// -

	/*
	   Either:
	   - `otlp` for any standard OpenTelemetry collector, or `file://...` JSONL output when `OTEL_EXPORTER_OTLP_ENDPOINT` is a file URL.
	   - `sentry` for Sentry (which is OpenTelemetry-compatible, however requires its own specific configuration.)
	   - `logger` for local logging to the console. This is only really useful for Storyden developers and is very noisy.
	*/
	OTELProvider string `default:"" envconfig:"OTEL_PROVIDER"`
	/*
	   The collector endpoint for sending OTEL data.

	   This also supports file output for local profiling when `OTEL_PROVIDER=otlp`
	   by setting a `file://` URL, for example: `file:///tmp/storyden-traces.jsonl`
	   or `file:./otel-logs.jsonl`.
	*/
	OTELEndpoint url.URL `default:"" envconfig:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	// When `OTEL_PROVIDER` is set to `sentry`, this is the DSN for the Sentry project.
	SentryDSN string `default:"" envconfig:"SENTRY_DSN"`
	/*
	   Full URL of an [ntfy](https://ntfy.sh) topic, for example `https://ntfy.sh/my-secret-topic`. When set, Storyden sends an alert to this topic when a new kind of server error appears, a resolved one comes back, or errors suddenly pile up. Nothing is sent while everything is healthy.

	   Alerts contain only the route and a count, never error details, but anyone who knows a topic name on the public ntfy.sh server can read it, so pick a long random name or use an access token.
	*/
	NtfyURL string `default:"" envconfig:"NTFY_URL"`
	// Optional access token for a protected ntfy topic, sent as a bearer token.
	NtfyToken string `default:"" envconfig:"NTFY_TOKEN"`

	// -
	// Push notifications
	// -

	// Set to `false` to disable Web Push notifications entirely.
	PushNotificationsEnabled bool `default:"true" envconfig:"PUSH_NOTIFICATIONS_ENABLED"`
	// Optional VAPID public key (URL-safe base64). Must be set together with `PUSH_VAPID_PRIVATE_KEY`. When unset, a key pair is generated and stored automatically.
	PushVAPIDPublicKey string `envconfig:"PUSH_VAPID_PUBLIC_KEY"`
	// Optional VAPID private key (URL-safe base64). Must be set together with `PUSH_VAPID_PUBLIC_KEY`.
	PushVAPIDPrivateKey string `envconfig:"PUSH_VAPID_PRIVATE_KEY"`
	// Contact for push services, either a `mailto:` address or an `https:` URL. Defaults to `PUBLIC_WEB_ADDRESS`.
	PushVAPIDSubject string `envconfig:"PUSH_VAPID_SUBJECT"`

	// -
	// Email
	// -

	/*
	   Either:

	   - unset (default) for no email sending. Email sending is not a requirement for a production deployment.
	   - `smtp` for SMTP-based email sending through any SMTP server.
	   - `sendgrid` for SendGrid based email sending.
	   - `mock` for logging emails to the console. Only useful for Storyden developers and testing.
	*/
	EmailProvider string `envconfig:"EMAIL_PROVIDER"`
	/*
	   The hostname of the SMTP server. This is required for sending emails via SMTP.

	   This is typically something like `smtp.gmail.com`, `smtp.outlook.com`, or your organization's SMTP server.
	*/
	SMTPHost string `envconfig:"SMTP_HOST"`
	/*
	   The port of the SMTP server. This is required for sending emails via SMTP.

	   Common values are:
	   - `587` for STARTTLS (recommended)
	   - `465` for implicit TLS/SSL
	   - `25` for unencrypted SMTP (not recommended for production)
	*/
	SMTPPort int `envconfig:"SMTP_PORT"`
	// The username for SMTP authentication. This is typically your email address.
	SMTPUsername string `envconfig:"SMTP_USERNAME"`
	// The password for SMTP authentication. For services like Gmail, this may be an "app password" rather than your regular password.
	SMTPPassword string `envconfig:"SMTP_PASSWORD"`
	/*
	   The name that will be used as the sender name for emails sent via SMTP.

	   This is typically the name of your community or organisation.
	*/
	SMTPFromName string `envconfig:"SMTP_FROM_NAME"`
	/*
	   The email address that will be used as the sender address for emails sent via SMTP.

	   This is typically a no-reply address, such as `no-reply@<your-domain>`.
	*/
	SMTPFromAddress string `envconfig:"SMTP_FROM_ADDRESS"`
	/*
	   Whether to require TLS encryption for SMTP connections.

	   When enabled, Storyden uses implicit TLS on port `465` and STARTTLS on other ports.
	   Set to `false` only if your SMTP server does not support encryption (not recommended).
	*/
	SMTPUseTLS bool `default:"true" envconfig:"SMTP_USE_TLS"`
	/*
	   The name that will be used as the sender name for emails sent via SendGrid.

	   This is typically the name of your community or organisation.
	*/
	SendGridFromName string `envconfig:"SENDGRID_FROM_NAME"`
	/*
	   The email address that will be used as the sender address for emails sent via SendGrid.

	   This is typically a no-reply address, such as `no-reply@<your-domain>`.
	*/
	SendGridFromAddress string `envconfig:"SENDGRID_FROM_ADDRESS"`
	/*
	   The API key for the SendGrid account. This is required for sending emails via SendGrid.

	   This is typically a long string of characters that you can generate in the SendGrid dashboard.
	*/
	SendGridAPIKey string `envconfig:"SENDGRID_API_KEY"`

	// -
	// Authentication
	// -

	/*
	   The secret key used to sign JWT tokens. This is used for authentication and should be kept secret.

	   This is typically a long string of characters that you can generate using a secure random generator such as `openssl rand -hex 12`.

	   The JWT secret is required if you enable any of the OAuth providers or enable email features. This is because JWTs are used to verify callbacks as well as verify password-reset and other tokens.
	*/
	JWTSecret []byte `envconfig:"JWT_SECRET"`
	// Enable Google SSO authentication.
	GoogleEnabled bool `envconfig:"OAUTH_GOOGLE_ENABLED"`
	// The client ID for the Google OAuth2 application.
	GoogleClientID string `envconfig:"OAUTH_GOOGLE_CLIENT_ID"`
	// The client secret for the Google OAuth2 application.
	GoogleClientSecret string `envconfig:"OAUTH_GOOGLE_CLIENT_SECRET"`
	// Enable GitHub SSO authentication.
	GitHubEnabled bool `envconfig:"OAUTH_GITHUB_ENABLED"`
	// The client ID for the GitHub OAuth2 application.
	GitHubClientID string `envconfig:"OAUTH_GITHUB_CLIENT_ID"`
	// The client secret for the GitHub OAuth2 application.
	GitHubClientSecret string `envconfig:"OAUTH_GITHUB_CLIENT_SECRET"`
	// Enable Discord SSO authentication.
	DiscordEnabled bool `envconfig:"OAUTH_DISCORD_ENABLED"`
	// The client ID for the Discord OAuth2 application.
	DiscordClientID string `envconfig:"OAUTH_DISCORD_CLIENT_ID"`
	// The client secret for the Discord OAuth2 application.
	DiscordClientSecret string `envconfig:"OAUTH_DISCORD_CLIENT_SECRET"`
	// Enable Keycloak OIDC authentication.
	KeycloakEnabled bool `envconfig:"OAUTH_KEYCLOAK_ENABLED"`
	// The client ID for the Keycloak OAuth2 application.
	KeycloakClientID string `envconfig:"OAUTH_KEYCLOAK_CLIENT_ID"`
	// The client secret for the Keycloak OAuth2 application.
	KeycloakClientSecret string `envconfig:"OAUTH_KEYCLOAK_CLIENT_SECRET"`
	// The issuer/discovery URL for the Keycloak realm (e.g. https://auth.example.com/realms/YourRealm).
	KeycloakIssuerURL url.URL `envconfig:"OAUTH_KEYCLOAK_ISSUER_URL"`
	// Enable Storyden's built-in OAuth2/OIDC authorization server endpoints.
	OAuthEnabled bool `envconfig:"OAUTH_ENABLED"`
	// Access token lifetime for Storyden OAuth tokens.
	OAuthAccessTokenTTL time.Duration `default:"15m" envconfig:"OAUTH_ACCESS_TOKEN_TTL"`
	// Refresh token lifetime for Storyden OAuth tokens.
	OAuthRefreshTokenTTL time.Duration `default:"720h" envconfig:"OAUTH_REFRESH_TOKEN_TTL"`
	// Device code lifetime for the OAuth Device Authorization Grant.
	OAuthDeviceCodeTTL time.Duration `default:"10m" envconfig:"OAUTH_DEVICE_CODE_TTL"`
	// Poll interval used by device flow responses.
	OAuthDevicePollEvery time.Duration `default:"5s" envconfig:"OAUTH_DEVICE_POLL_EVERY"`
	// Frontend URL used by OAuth Device Authorization Grant users to approve or deny consent.
	OAuthDeviceAuthorisationConsentURL url.URL `envconfig:"OAUTH_DEVICE_AUTHORISATION_CONSENT_URL"`
	// Frontend URL used by OAuth Authorization Code Grant users to approve or deny consent.
	OAuthAuthorisationCodeConsentURL url.URL `envconfig:"OAUTH_AUTHORISATION_CODE_CONSENT_URL"`
	// Base64-encoded PEM private signing key used for OAuth2/OIDC JWT signing.
	OAuthSigningKeyBase64 string `envconfig:"OAUTH_SIGNING_KEY_BASE64"`
	// Optional JWT key ID (kid) for OAuth signing keys.
	OAuthSigningKeyID string `envconfig:"OAUTH_SIGNING_KEY_ID"`
	// Enable RFC 7591 OAuth 2.0 Dynamic Client Registration.
	OAuthDynamicRegistrationEnabled bool `default:"false" envconfig:"OAUTH_DYNAMIC_REGISTRATION_ENABLED"`
	// Advertise and accept OAuth Client ID Metadata Documents (CIMD), letting clients identify themselves with an https URL client_id that resolves to a hosted metadata document instead of pre-registering.
	OAuthClientIDMetadataDocumentEnabled bool `default:"false" envconfig:"OAUTH_CIMD_ENABLED"`
	// Comma-separated list of permission scopes a CIMD client may request. Empty uses a conservative read-only default. Privileged scopes are still gated by OAUTH_CIMD_ALLOW_PRIVILEGED_SCOPES.
	OAuthCIMDAllowedScopes []string `envconfig:"OAUTH_CIMD_ALLOWED_SCOPES"`
	/*
	   Allow privileged/administrative permission scopes to be granted to CIMD clients.

	   Off by default; only enable for trusted, controlled deployments.
	*/
	OAuthCIMDAllowPrivilegedScopes bool `envconfig:"OAUTH_CIMD_ALLOW_PRIVILEGED_SCOPES"`
	// Relax CIMD metadata fetching restrictions (allow http, private hosts and skip TLS verification). For local development and testing only; never set in production.
	OAuthCIMDAllowInsecureFetch bool `envconfig:"OAUTH_CIMD_ALLOW_INSECURE_FETCH"`

	// -
	// SMS
	// -

	/*
	   Either:

	   - unset (default) for no SMS sending. SMS sending is not a requirement for a production deployment.
	   - `twilio` for Twilio based SMS sending.
	   - `mock` for logging SMS to the console. Only useful for Storyden developers and testing.
	*/
	SMSProvider string `envconfig:"SMS_PROVIDER"`
	/*
	   The account SID for the Twilio account.

	   This is typically a long string of characters that you can view in the Twilio dashboard.
	*/
	TwilioAccountSID string `envconfig:"TWILIO_ACCOUNT_SID"`
	// The phone number that will be used as the sender number for SMS sent via Twilio.
	TwilioPhoneNumber string `envconfig:"TWILIO_PHONE_NUMBER"`
	/*
	   The auth token for the Twilio account. This is required for sending SMS via Twilio.

	   This is typically a long string of characters that you can generate in the Twilio dashboard.
	*/
	TwilioAuthToken string `envconfig:"TWILIO_AUTH_TOKEN"`

	// -
	// Assets/file storage
	// -

	/*
	   Either:

	   - `local` for local file storage.
	   - `s3` for any Amazon S3-compatible storage, such as S3 itself (obviously...), Google Cloud Storage, Cloudflare R2, Minio, etc.
	*/
	AssetStorageType string `envconfig:"ASSET_STORAGE_TYPE"`
	// When `ASSET_STORAGE_TYPE` is set to `local`, this is the path to the directory where files will be stored.
	AssetStorageLocalPath string `envconfig:"ASSET_STORAGE_LOCAL_PATH"`
	/*
	   Additional directories for local file storage, comma-separated, such as a directory on an external disk. Use this to grow storage beyond the disk that holds `ASSET_STORAGE_LOCAL_PATH`.

	   A directory is only used while it contains a file named `.storyden-volume`. This guards against writing into an empty mount point while the disk is unplugged. New files go to the first extra directory with at least `ASSET_STORAGE_MIN_FREE_GB` free, then to the primary path. Files are read from whichever directory holds them, so existing files never need to move.
	*/
	AssetStorageExtraPaths []string `envconfig:"ASSET_STORAGE_EXTRA_PATHS"`
	// The free space in gigabytes a local storage directory must keep before new files skip it for the next one. When no directory has this much left, files go to the one with the most free space.
	AssetStorageMinFreeGB int `default:"20" envconfig:"ASSET_STORAGE_MIN_FREE_GB"`
	/*
	   The largest request body the API will accept, in megabytes. This bounds
	   every upload: attachments, avatars, site icons and banners.

	   Raise it if your community shares large documents or video, but bear in
	   mind that image uploads are decoded in memory to be resized, so a very
	   high value on a small VM can exhaust available RAM.
	*/
	MaxUploadSizeMB int `default:"50" envconfig:"MAX_UPLOAD_SIZE_MB"`
	// When `ASSET_STORAGE_TYPE` is set to `s3`, this determines whether or not to use HTTPS for the S3 connection. You should always set this to `true` unless your S3-compatible storage provider is internally but not publicly accessible, such as in a Kubernetes cluster or running on the same host.
	S3Secure bool `default:"true" envconfig:"S3_SECURE"`
	// The endpoint for the S3-compatible storage provider. This is typically the base URL of the provider, such as `https://s3.amazonaws.com` for AWS S3, or `https://storage.googleapis.com` for Google Cloud Storage, etc.
	S3Endpoint string `envconfig:"S3_ENDPOINT"`
	// The bucket name for Storyden assets to be stored in.
	S3Bucket string `envconfig:"S3_BUCKET"`
	/*
	   Most S3-compatible storage providers require a region to be specified. This is typically the region in which the bucket is located, such as `us-east-1` for AWS S3.

	   However, some providers do not use regions but S3-compatible clients still require this to be set. In most cases, the provider will give you a value for this, such as `auto` when using Cloudflare R2.
	*/
	S3Region string `envconfig:"S3_REGION"`
	// The access key for the S3-compatible storage provider.
	S3AccessKey string `envconfig:"S3_ACCESS_KEY"`
	// The secret key for the S3-compatible storage provider.
	S3SecretKey string `envconfig:"S3_SECRET_KEY"`

	// -
	// Cache
	// -

	/*
	   When empty, caching will use an efficient in-memory store. This is usually fine for small to medium-sized deployments however it's worth keeping an eye on your deployment's machine memory usage.

	   When set to `redis`, Storyden will use Redis as a cache provider. This is recommended for larger deployments that receive a lot of traffic. The cache provider is also used for the rate limiter so that it can be shared across multiple instances of Storyden.

	   This is necessary for deploying replica instances of Storyden that are backed by the same persistence layers (database, asset storage, etc.)
	*/
	CacheProvider string `default:"" envconfig:"CACHE_PROVIDER"`
	/*
	   The Redis URL to connect to.

	   This is a full URL with `redis://` as the scheme. You can set the username and password using the URL format, for example: `redis://<username>:<password>@<host>:<port>`.
	*/
	RedisURL url.URL `default:"" envconfig:"REDIS_URL"`

	// -
	// Search features
	// -

	/*
	   Either:

	   - `database` for the default database-driven search.  This is not recommended for larger deployments as it does not scale well and has limited search quality.
	   - `bleve` for Bleve. This is a local full-text search engine that is fast and efficient for small to medium-sized deployments. This is best used when you are using local disk storage, such as SQLite and local asset storage.
	   - `redis` for Redisearch. This is a fast and efficient search provider that is recommended for larger deployments. This is recommended if your environment is ephemeral and you're already using external providers for database and asset storage.
	*/
	SearchProvider string `default:"database" envconfig:"SEARCH_PROVIDER"`
	/*
	   When using `SEARCH_PROVIDER` set to either `bleve` or `redis`, this is the number of items that will be indexed in a single batch.

	   Increasing this value will improve indexing performance, but will also increase memory usage during indexing.
	*/
	SearchIndexChunkSize int `default:"1000" envconfig:"SEARCH_INDEX_CHUNK_SIZE"`
	// The path to the directory where Bleve will store search indexes. Only used when `SEARCH_PROVIDER` is set to `bleve`.
	BlevePath string `default:"data/bleve" envconfig:"BLEVE_PATH"`
	// The name of the Redis search index. Only used when `SEARCH_PROVIDER` is set to `redis`.
	RedisSearchIndexName string `default:"storyden" envconfig:"REDIS_SEARCH_INDEX_NAME"`

	// -
	// OCR features
	// -

	// Whether text extraction processing for uploaded images and documents is enabled.
	OCREnabled bool `default:"true" envconfig:"OCR_ENABLED"`
	/*
	   The OCR engine provider used for images and for rasterised (scanned) PDF pages.
	   - `tesseract` for local Tesseract OCR CLI binary, layered with PDF text-layer extraction (poppler's `pdftotext` in a separate, memory-capped process when installed, otherwise a pure-Go reader, so no external binary is required for digital PDFs).
	   - `textlayer` disables the Tesseract/rasterisation fallback entirely and only extracts embedded PDF text layers. Useful when no OCR binaries are installed.
	   - `openai_vision` for OpenAI Vision API image text extraction, layered the same way as `tesseract`.
	   - `mock` for testing or development without external dependencies.
	*/
	OCRProvider string `default:"tesseract" envconfig:"OCR_PROVIDER"`
	// Comma-separated list of OCR languages to pass to the OCR engine (e.g. deu,eng).
	OCRLanguages []string `default:"deu,eng" envconfig:"OCR_LANGUAGES"`
	// Maximum file size in megabytes for assets to be processed by OCR.
	OCRMaxFileSizeMB int `default:"10" envconfig:"OCR_MAX_FILE_SIZE_MB"`
	// Maximum number of characters of extracted text stored per asset. Longer results are truncated.
	OCRMaxTextLength int `default:"200000" envconfig:"OCR_MAX_TEXT_LENGTH"`
	// Path or command name for the Tesseract executable.
	TesseractBinaryPath string `default:"tesseract" envconfig:"TESSERACT_BINARY_PATH"`
	// Whether to fall back to rasterising scanned PDFs (pages with no usable embedded text layer) into images and running them through the OCR engine. Requires `pdftoppm` (from poppler-utils) to be installed.
	OCRPDFRasterizeEnabled bool `default:"true" envconfig:"OCR_PDF_RASTERIZE_ENABLED"`
	// Path or command name for the `pdftoppm` (poppler-utils) executable, used to rasterise scanned PDF pages before OCR.
	PDFToPPMBinaryPath string `default:"pdftoppm" envconfig:"PDFTOPPM_BINARY_PATH"`
	// Maximum number of pages to rasterise and OCR per PDF.
	OCRPDFMaxPages int `default:"20" envconfig:"OCR_PDF_MAX_PAGES"`
	// Resolution in DPI used when rasterising PDF pages for OCR.
	OCRPDFDPI int `default:"200" envconfig:"OCR_PDF_DPI"`
	// Whether to automatically process previously-uploaded assets that are still pending text extraction shortly after the server starts.
	OCRBackfillEnabled bool `default:"true" envconfig:"OCR_BACKFILL_ENABLED"`
	// Number of pending assets to process per batch during the startup backfill.
	OCRBackfillBatchSize int `default:"25" envconfig:"OCR_BACKFILL_BATCH_SIZE"`
	// Assets stuck in the `processing` status for longer than this duration (e.g. due to a crash mid-processing) are considered failed and picked up again.
	OCRStuckTimeout time.Duration `default:"15m" envconfig:"OCR_STUCK_TIMEOUT"`
	// Maximum duration allowed for a single asset's text extraction (e.g. Tesseract/rasterisation). An asset that exceeds this is marked skipped rather than retried, so a single pathological file can't tie up the OCR worker indefinitely.
	OCRTimeout time.Duration `default:"60s" envconfig:"OCR_TIMEOUT"`

	// -
	// Message queue
	// -

	/*
	   Either:

	   - Default (no value): in-memory Go channels. This is fast and efficient, but not persistent across restarts and will add a bit of memory usage to the process.
	   - `amqp`: RabbitMQ. This is a persistent message queue that is fast and reliable. It is recommended for larger deployments and is necessary for deploying replica instances of Storyden.
	*/
	QueueType string `default:"internal" envconfig:"QUEUE_TYPE"`
	/*
	   The RabbitMQ URL to connect to.

	   This is a full URL with `amqp://` as the scheme. You can set the username and password using the URL format, for example: `amqp://<username>:<password>@<host>:<port>`.

	   The default value is `amqp://guest:guest@localhost:5672/` which is the default RabbitMQ URL.

	   Storyden does not currently support `amqps://` (secure) URLs, but this will be added soon.
	*/
	AmqpURL string `default:"amqp://guest:guest@localhost:5672/" envconfig:"AMQP_URL"`
	/*
	   The maximum number of times a failed message will be retried before being moved to the dead letter queue.

	   Messages are retried with exponential backoff starting at 1 second and doubling each time up to a maximum of 1 minute between retries.
	*/
	QueueMaxRetries int `default:"5" envconfig:"QUEUE_MAX_RETRIES"`
	// The initial interval to wait before the first retry attempt.
	QueueRetryInitialInterval time.Duration `default:"1s" envconfig:"QUEUE_RETRY_INITIAL_INTERVAL"`
	// The maximum interval to wait between retry attempts. The exponential backoff will not exceed this value.
	QueueRetryMaxInterval time.Duration `default:"1m" envconfig:"QUEUE_RETRY_MAX_INTERVAL"`

	// -
	// Plugins
	// -

	/*
	   The directory where plugin files will be extracted and stored. Each plugin gets its own subdirectory keyed by the plugin installation ID.

	   This directory should be persistent and writable by the Storyden process.
	*/
	PluginDataPath string `default:"./data/plugins" envconfig:"PLUGIN_DATA_PATH"`
	/*
	   The directory where local Robot workspace instance files will be stored. Each workspace instance gets its own subdirectory keyed by the workspace instance ID.

	   This directory should be persistent and writable by the Storyden process when local Robot workspaces are used.
	*/
	RobotWorkspaceDataPath string `default:"./data/robot-workspaces" envconfig:"ROBOT_WORKSPACE_DATA_PATH"`
	/*
	   The plugin runtime provider. Different runtime providers offer different security guarantees. The simplest is `local` which just runs the plugin as a child process on the same machine as Storyden.

	   - `none`: disables plugins entirely. Plugin APIs return a permission error and instance capabilities will not include `plugins`.
	   - `local`: runs supervised plugins as local child processes on the same machine as Storyden.
	   - `sprites`: runs supervised plugins in isolated [Sprites](https://docs.sprites.dev/) runtimes.
	*/
	PluginRuntimeProvider string `default:"local" envconfig:"PLUGIN_RUNTIME_PROVIDER"`
	/*
	   Required when `PLUGIN_RUNTIME_PROVIDER` is set to `sprites`.

	   This is the API key Storyden uses to create and manage plugin runtimes on Sprites.
	*/
	SpritesAPIKey string `envconfig:"SPRITES_API_KEY"`
	/*
	   Maximum number of consecutive restart attempts for a supervised plugin before marking it as errored.

	   When a plugin crashes during startup (before the runtime crash threshold), the restart counter increments. After exceeding this limit, the plugin transitions to an error state and stops attempting restarts.
	*/
	PluginMaxRestartAttempts int `default:"3" envconfig:"PLUGIN_MAX_RESTART_ATTEMPTS"`
	/*
	   Maximum backoff duration between plugin restart attempts.

	   Restart delays use exponential backoff (1s, 2s, 4s, 8s, ...) capped at this maximum value.
	*/
	PluginMaxBackoffDuration time.Duration `default:"60s" envconfig:"PLUGIN_MAX_BACKOFF_DURATION"`
	/*
	   Time threshold to distinguish between startup crashes and runtime crashes.

	   If a plugin runs successfully for longer than this duration before crashing, it's considered a "runtime crash" and the restart counter is reset. This allows plugins that crash after running for a while (hours/days) to restart without being penalized by the startup crash limit.
	*/
	PluginRuntimeCrashThreshold time.Duration `default:"30s" envconfig:"PLUGIN_RUNTIME_CRASH_THRESHOLD"`
	/*
	   Backoff duration used specifically for runtime crashes (crashes that occur after the plugin has been running for longer than the runtime crash threshold).

	   This is typically shorter than the exponential backoff used for startup crashes, as runtime crashes are less likely to be configuration issues.
	*/
	PluginRuntimeCrashBackoff time.Duration `default:"5s" envconfig:"PLUGIN_RUNTIME_CRASH_BACKOFF"`

	// -
	// Artificial intelligence/language models
	// -

	/*
	   Enables the Model Context Provider server, accessible via SSE at `/mcp`.

	   This is used to integrate Storyden into agentic workflow engines and other language model tooling.

	   See [the documentation](https://storyden.org/docs/introduction/mcp) for more information.
	*/
	MCPEnabled bool `default:"false" envconfig:"MCP_ENABLED"`
	/*
	   Allow robots to connect to external MCP servers on loopback or private network addresses.

	   Off by default to protect against server-side request forgery. Only enable when the MCP servers you configure live on a trusted internal network, or for local development and testing.
	*/
	RobotMCPAllowPrivateHosts bool `default:"false" envconfig:"ROBOT_MCP_ALLOW_PRIVATE_HOSTS"`
	/*
	   The provider for language model features.

	   `openai` is currently the only supported provider. It works with any OpenAI-compatible API, such as a self-hosted Ollama instance, by setting `OPENAI_BASE_URL`.
	*/
	LanguageModelProvider string `envconfig:"LANGUAGE_MODEL_PROVIDER"`
	// When `LANGUAGE_MODEL_PROVIDER` is set to `openai`, this is the API key for the OpenAI API. Optional when `OPENAI_BASE_URL` points to a server that does not require a key, such as Ollama.
	OpenAIKey string `envconfig:"OPENAI_API_KEY"`
	// Base URL of an OpenAI-compatible API. Leave empty for the official OpenAI API. For Ollama use e.g. `http://ollama:11434/v1`.
	OpenAIBaseURL string `envconfig:"OPENAI_BASE_URL"`
	// The chat model used for generative features such as tag, title and summary suggestions.
	LanguageModelChatModel string `default:"gpt-4.1" envconfig:"LANGUAGE_MODEL_CHAT_MODEL"`
	// An optional smaller chat model for features where a member is waiting for the answer. Leave empty to use `LANGUAGE_MODEL_CHAT_MODEL`. With Ollama on a CPU-only server `qwen2.5:1.5b` answers about twice as fast as `qwen2.5:3b`.
	LanguageModelFastModel string `envconfig:"LANGUAGE_MODEL_FAST_MODEL"`
	// An optional larger chat model for background work nobody waits for, such as PDF summaries prepared at night. Leave empty to use `LANGUAGE_MODEL_CHAT_MODEL`. With Ollama `qwen2.5:7b` gives much better summaries than `qwen2.5:3b` but needs about 5 GB of memory.
	LanguageModelBackgroundModel string `envconfig:"LANGUAGE_MODEL_BACKGROUND_MODEL"`
	// The embedding model used by the Semdex.
	LanguageModelEmbeddingModel string `default:"text-embedding-3-large" envconfig:"LANGUAGE_MODEL_EMBEDDING_MODEL"`

	// -
	// Semdex
	// -

	/*
	   Either:
	   - `chromem` for an experimental local vector database. This is not recommended for use in large deployments as it's rather slow and memory-hungry.
	   - `pinecone` for Pinecone, a fully managed vector database.
	*/
	SemdexProvider string `default:"" envconfig:"SEMDEX_PROVIDER"`

	// -
	// Local Semdex
	// -

	// The path to the directory where Chromem will store vector indexes.
	SemdexLocalPath string `default:"data/semdex" envconfig:"SEMDEX_LOCAL_PATH"`

	// -
	// Pinecone Semdex
	// -

	// Your Pinecone API key. This is required for all Pinecone API requests.
	PineconeAPIKey string `envconfig:"PINECONE_API_KEY"`
	// The index name that Storyden will use in your Pinecone workspace.
	PineconeIndex string `envconfig:"PINECONE_INDEX"`
	// This value is dependent on the underlying OpenAI configuration. Currently this is static and set to 3072 dimensions. In future, Storyden will provide more flexible configuration for language model providers.
	PineconeDimensions int32 `envconfig:"PINECONE_DIMENSIONS"`
	// Pinecone provides hosting on different cloud providers, see the Pinecone documentation for more information. The cloud provider you choose will be reflected in your Pinecone dashboard.
	PineconeCloud string `envconfig:"PINECONE_CLOUD"`
	// Same as above, but for the region. As with any third party providers, it's recommended to choose the region closest to both your Storyden deployment and your community members for best performance and experience.
	PineconeRegion string `envconfig:"PINECONE_REGION"`

	// -
	// Google Drive
	// -

	/*
	   The service account key, either as raw JSON or base64 encoded. Base64 is usually easier to pass through deployment tooling that dislikes multi-line values. Takes precedence over `GOOGLE_DRIVE_SERVICE_ACCOUNT_FILE`.

	   Set to `mock` to browse a small in-memory folder tree instead of Google Drive. This is for local development and end-to-end tests; never use it in production.
	*/
	GoogleDriveServiceAccountJSON string `envconfig:"GOOGLE_DRIVE_SERVICE_ACCOUNT_JSON"`
	// Path to the service account key file on disk. An alternative to `GOOGLE_DRIVE_SERVICE_ACCOUNT_JSON` for deployments that mount secrets as files.
	GoogleDriveServiceAccountFile string `envconfig:"GOOGLE_DRIVE_SERVICE_ACCOUNT_FILE"`
	// How long folder listings are cached for. Drive enforces per-project API quotas and every navigation step would otherwise cost several requests. Lower this if folder contents change often and members need to see updates immediately.
	GoogleDriveCacheTTL time.Duration `default:"1m" envconfig:"GOOGLE_DRIVE_CACHE_TTL"`
}

package api

import (
	"fmt"
	"maps"
	"mime"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Channels are the values of channel, in catalogue order.
var Channels = []string{"EMAIL_SUBJECT", "EMAIL_SUBJECT_BODY", "SMS_EMS", "PUSH_NOTIFICATION", "IN_APP_BODY",
	"WEB_PAGE", "WEB_BANNER", "ADWORD", "FACEBOOK_AD", "LINKEDIN_AD", "DIRECT_MAIL"}

// DefaultChannel is the channel the API uses when a request names none.
const DefaultChannel = "EMAIL_SUBJECT"

// ChannelTouchpoints lists the touchpoint keys each channel accepts.
var ChannelTouchpoints = map[string][]string{
	"EMAIL_SUBJECT":      {"text"},
	"EMAIL_SUBJECT_BODY": {"subject_line", "preheader", "headline", "subheadline", "body", "cta"},
	"SMS_EMS":            {"text"},
	"PUSH_NOTIFICATION":  {"headline", "body"},
	"IN_APP_BODY":        {"header", "subheadline", "body", "cta"},
	"WEB_PAGE":           {"preheadline", "headline", "subheadline", "body", "cta"},
	"WEB_BANNER":         {"preheadline", "headline", "subheadline", "body", "cta"},
	"ADWORD":             {"headline", "description"},
	"FACEBOOK_AD":        {"text", "headline", "link_description"},
	"LINKEDIN_AD":        {"text", "headline", "link_description"},
	"DIRECT_MAIL": {"envelope_front", "envelope_back", "letter_preheadline", "letter_headline",
		"letter_subheadline", "letter_body", "letter_cta", "letter_closing"},
}

// DisplayChannels are the values of displayChannel.
var DisplayChannels = []string{"ADWORD", "APP_STORE_PAGE", "AUTOMATED_CALL_PROMPT", "BILLBOARD", "CALL_CENTER_SCRIPT",
	"CREATE_FROM_BRIEF", "CUSTOMER_SUPPORT_CHAT", "DESKTOP_NOTIFICATION", "DIRECT_MAIL", "DISPLAY_BANNER", "EMAIL",
	"EMAIL_BANNER", "EMAIL_BODY", "EMAIL_SUBJECT", "EMAIL_SUBJECT_BODY", "FACEBOOK_AD", "FLASH_SMS", "FLYER",
	"GMAIL_SPONSORED_PROMOTION", "INLINE_AD", "IN_APP_BODY", "JOURNEY", "LINKEDIN_AD", "MMS", "MOBILE_APP",
	"MULTI_CHANNEL_TEST", "OUT_OF_HOME_AD", "POS", "PUSH_NOTIFICATION", "PUSH_NOTIFICATION_IN_APP_BODY",
	"RADIO_SCRIPT", "SMS_EMS", "SNAPCHAT", "TEST_PREHEADER", "TIK_TOK", "WEB_BANNER", "WEB_PAGE", "WHATSAPP"}

// Industries are the values of account.industry.
var Industries = []string{"AUTOMOTIVE", "B2B_SERVICES", "CHARITIES_GOOD_WILL", "CONSUMER_GOODS_SERVICES", "DATING",
	"EDUCATION", "ENERGY", "FASHION_APPAREL", "FINANCIAL_SERVICES", "GAMING_GAMBLING", "HEALTHCARE", "INSURANCE",
	"INTERNET_CABLE", "MEDIA_ENTERTAINMENT", "OTHER", "RETAIL_ECOMMERCE", "TECHNOLOGY_APPS_SOFTWARE",
	"TELECOMMUNICATIONS", "TRAVEL_HOTELS"}

// ResponseCategories are the values of an uplift request's responseCategories.
var ResponseCategories = []string{"Click", "Conversion", "Open"}

// Limits from the API specification.
const (
	MaxScoreVariants       = 4
	MaxPerformanceVariants = 10
	MaxTouchpointLength    = 65536
	MaxContextLength       = 30000
	MaxAlwaysUse           = 10
	MaxAlwaysUseLength     = 100
	MaxWaitSeconds         = 50
	MaxAssetAttributes     = 20
	MaxAssetListLimit      = 200
	MaxExpiresInDays       = 90
	MaxAssetPathLength     = 512
)

// Visibilities are the values of an asset's visibility.
var Visibilities = []string{"public", "private"}

var (
	countryRe   = regexp.MustCompile(`^[A-Z]{2}$`)
	languageRe  = regexp.MustCompile(`^[a-z]{2,3}$`)
	jobIDRe     = regexp.MustCompile(`^job_[0-9a-f]{32}$`)
	uuidRe      = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	attrKeyRe   = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
	bucketKeyRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)
	reservedKey = []string{"filename", "content-type", "owner", "objectId", "version", "contentLength", "expiresAt"}
)

// ValidationError lists every invalid field of a request.
type ValidationError []ErrorDetail

func (v ValidationError) Error() string {
	parts := make([]string, len(v))
	for i, d := range v {
		parts[i] = d.Field + ": " + d.Reason
	}
	return strings.Join(parts, "\n")
}

type checker struct{ errs ValidationError }

func (c *checker) add(field, format string, args ...any) {
	c.errs = append(c.errs, ErrorDetail{Field: field, Reason: fmt.Sprintf(format, args...)})
}

func (c *checker) err() error {
	if len(c.errs) == 0 {
		return nil
	}
	return c.errs
}

func (c *checker) oneOf(field, v string, allowed []string) {
	if v != "" && !slices.Contains(allowed, v) {
		c.add(field, "%q is not one of %s", v, strings.Join(allowed, ", "))
	}
}

func (c *checker) length(field, v string, minLen, maxLen int) {
	n := utf8.RuneCountInString(strings.TrimSpace(v))
	switch {
	case n < minLen && minLen == 1:
		c.add(field, "is required")
	case n < minLen || n > maxLen:
		c.add(field, "must be %d to %d characters (got %d)", minLen, maxLen, n)
	}
}

func (c *checker) channels(channel, display string) {
	c.oneOf("channel", channel, Channels)
	c.oneOf("displayChannel", display, DisplayChannels)
}

func (c *checker) account(a Account) {
	c.length("account.name", a.Name, 1, 256)
	c.oneOf("account.industry", a.Industry, Industries)
	if a.Country != "" && !countryRe.MatchString(a.Country) {
		c.add("account.country", "must be two capital letters, such as US or GR")
	}
	if a.Region != "" {
		c.length("account.region", a.Region, 1, 64)
	}
	if a.Language != "" && !languageRe.MatchString(a.Language) {
		c.add("account.language", "must be a lower-case language code without region, such as en or fr")
	}
	if a.ParentID < 0 {
		c.add("account.parentId", "must be at least 1")
	}
}

func (c *checker) touchpoints(field, channel string, t Touchpoints) {
	if len(t) == 0 {
		c.add(field, "needs at least one touchpoint, such as {\"text\": \"...\"}")
		return
	}
	if channel == "" {
		channel = DefaultChannel
	}
	allowed, known := ChannelTouchpoints[channel]
	anyKey := len(t) == 1 && (channel == "EMAIL_SUBJECT" || channel == "SMS_EMS")
	for _, k := range slices.Sorted(maps.Keys(t)) {
		key := strings.ToLower(strings.TrimSpace(k))
		if known && !anyKey && !slices.Contains(allowed, key) {
			c.add(field+"."+k, "is not a touchpoint of %s; use %s", channel, strings.Join(allowed, ", "))
		}
		if n := utf8.RuneCountInString(t[k]); n < 1 || n > MaxTouchpointLength {
			c.add(field+"."+k, "must be 1 to %d characters", MaxTouchpointLength)
		}
	}
}

func (c *checker) limits(field string, m map[string]int) {
	for _, k := range slices.Sorted(maps.Keys(m)) {
		if v := m[k]; v < 1 || v > MaxTouchpointLength {
			c.add(field+"."+k, "must be 1 to %d", MaxTouchpointLength)
		}
	}
}

// Validate checks r against the API's rules.
func (r *ScoreRequest) Validate() error {
	var c checker
	c.channels(r.Channel, r.DisplayChannel)
	c.account(r.Account)
	if n := len(r.Variants); n < 1 || n > MaxScoreVariants {
		c.add("variants", "must hold 1 to %d variants (got %d)", MaxScoreVariants, n)
	}
	for i, v := range r.Variants {
		c.touchpoints(fmt.Sprintf("variants[%d]", i), r.Channel, v)
	}
	return c.err()
}

// Validate checks r against the API's rules.
func (r *OptimizeRequest) Validate() error {
	var c checker
	c.channels(r.Channel, r.DisplayChannel)
	c.account(r.Account)
	c.touchpoints("variant", r.Channel, r.Variant)
	c.guidance(r.Context, r.AlwaysUse, r.CharacterLimits, r.Generation)
	return c.err()
}

// guidance checks the generation guidance that optimize and create share.
func (c *checker) guidance(context string, alwaysUse []string, limits map[string]int, g *Generation) {
	if n := utf8.RuneCountInString(strings.TrimSpace(context)); n > MaxContextLength {
		c.add("context", "must be at most %d characters (got %d)", MaxContextLength, n)
	}
	if len(alwaysUse) > MaxAlwaysUse {
		c.add("alwaysUse", "must hold at most %d terms (got %d)", MaxAlwaysUse, len(alwaysUse))
	}
	for i, t := range alwaysUse {
		c.length(fmt.Sprintf("alwaysUse[%d]", i), t, 1, MaxAlwaysUseLength)
	}
	c.limits("characterLimits", limits)
	if g != nil {
		if g.AssistantID != "" {
			c.length("generation.assistantId", g.AssistantID, 1, 128)
		}
		if g.ContentSeedingEnabled == nil {
			c.add("generation.contentSeedingEnabled", "is required when generation is set; use true or false (--content-seeding)")
		}
	}
}

// Create limits.
const (
	MaxCreateVariants   = 15
	MaxCreateOffer      = 2000
	MaxCampaignIDLength = 128
)

// CreateScores are the scores a create run can return.
var CreateScores = []string{"performance", "compliance"}

// Validate checks r against the API's rules. The server requires account,
// although the spec marks it optional.
func (r *CreateRequest) Validate() error {
	var c checker
	if r.Channel == "" {
		c.add("channel", "is required: one of %s", strings.Join(Channels, ", "))
	}
	c.channels(r.Channel, r.DisplayChannel)
	c.account(r.Account)
	c.length("brief.offer", r.Brief.Offer, 1, MaxCreateOffer)
	if n := r.NumVariants; n != nil && (*n < 1 || *n > MaxCreateVariants) {
		c.add("numVariants", "must be 1 to %d (got %d)", MaxCreateVariants, *n)
	}
	for i, s := range r.Scores {
		if !slices.Contains(CreateScores, s) {
			c.add(fmt.Sprintf("scores[%d]", i), "%q is not one of %s", s, strings.Join(CreateScores, ", "))
		} else if slices.Index(r.Scores, s) != i {
			c.add(fmt.Sprintf("scores[%d]", i), "%q is listed twice", s)
		}
	}
	if id := r.CampaignID; id != "" {
		switch {
		case utf8.RuneCountInString(id) > MaxCampaignIDLength:
			c.add("campaignId", "must be 1 to %d characters", MaxCampaignIDLength)
		case strings.TrimSpace(id) != id:
			c.add("campaignId", "must not start or end with a space")
		case strings.IndexFunc(id, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0:
			c.add("campaignId", "must hold printable characters only")
		}
	}
	c.guidance(r.Context, r.AlwaysUse, r.CharacterLimits, r.Generation)
	return c.err()
}

// Validate checks r against the API's rules.
func (r *PerformanceRequest) Validate() error {
	var c checker
	c.channels(r.Channel, r.DisplayChannel)
	c.account(r.Account)
	if n := len(r.Variants); n < 1 || n > MaxPerformanceVariants {
		c.add("variants", "must hold 1 to %d variants (got %d)", MaxPerformanceVariants, n)
	}
	for i, v := range r.Variants {
		c.touchpoints(fmt.Sprintf("variants[%d]", i), r.Channel, v)
	}
	return c.err()
}

// Validate checks r against the API's rules.
func (r *UpliftRequest) Validate() error {
	var c checker
	c.channels(r.Channel, r.DisplayChannel)
	c.account(r.Account)
	c.touchpoints("variant", r.Channel, r.Variant)
	if len(r.ResponseCategories) > len(ResponseCategories) {
		c.add("responseCategories", "must hold at most %d categories", len(ResponseCategories))
	}
	seen := map[string]bool{}
	for i, rc := range r.ResponseCategories {
		f := fmt.Sprintf("responseCategories[%d]", i)
		if !slices.Contains(ResponseCategories, rc) {
			c.add(f, "%q is not one of %s", rc, strings.Join(ResponseCategories, ", "))
		} else if seen[rc] {
			c.add(f, "%q is listed twice", rc)
		}
		seen[rc] = true
	}
	return c.err()
}

// Validate checks m against the API's rules. maxBytes is the server's file
// size limit; 0 skips that check.
func (m *AssetMetadata) Validate(maxBytes int64) error {
	var c checker
	c.length("filename", m.Filename, 1, 255)
	if strings.ContainsFunc(m.Filename, isControl) {
		c.add("filename", "must not contain control characters")
	}
	if strings.TrimSpace(m.MimeType) == "" {
		c.add("mimeType", "is required, such as application/pdf")
	} else if _, _, err := mime.ParseMediaType(m.MimeType); err != nil || !strings.Contains(m.MimeType, "/") || strings.ContainsFunc(m.MimeType, isControl) {
		c.add("mimeType", "%q is not a media type such as application/pdf", m.MimeType)
	}
	switch {
	case m.Length < 1:
		c.add("length", "must be at least 1 byte; empty files cannot be uploaded")
	case maxBytes > 0 && m.Length > maxBytes:
		c.add("length", "file is %d bytes; the limit is %d", m.Length, maxBytes)
	}
	if m.ExpiresInDays != 0 && (m.ExpiresInDays < 1 || m.ExpiresInDays > MaxExpiresInDays) {
		c.add("expiresInDays", "must be 1 to %d", MaxExpiresInDays)
	}
	c.assetPlace(m.Path, m.Bucket, m.Visibility)
	if m.Owner != "" && !strings.Contains(m.Owner, "@") {
		c.add("owner", "must be an e-mail address")
	}
	if len(m.Attributes) > MaxAssetAttributes {
		c.add("attributes", "must hold at most %d keys (got %d)", MaxAssetAttributes, len(m.Attributes))
	}
	for _, k := range slices.Sorted(maps.Keys(m.Attributes)) {
		switch {
		case !attrKeyRe.MatchString(k):
			c.add("attributes."+k, "key must be 1 to 128 characters of A-Z, a-z, 0-9, '.', '_' or '-'")
		case slices.Contains(reservedKey, k):
			c.add("attributes."+k, "is reserved by the API")
		}
		if utf8.RuneCountInString(m.Attributes[k]) > 256 {
			c.add("attributes."+k, "value must be at most 256 characters")
		}
	}
	return c.err()
}

// assetPlace checks the optional path, bucket and visibility of an asset.
func (c *checker) assetPlace(path, bucket, visibility string) {
	if path != "" {
		c.assetPath("path", path)
	}
	if bucket != "" && !ValidBucketKey(bucket) {
		c.add("bucket", "%q is not a bucket key: 1 to 63 of a-z, 0-9, '_' and '-', starting with a letter or digit", bucket)
	}
	if visibility != "" {
		c.oneOf("visibility", visibility, Visibilities)
	}
}

// assetPath checks a path or folder: at most 512 characters, no control
// character, no leading "/", and no "..", "." or empty segment.
func (c *checker) assetPath(field, p string) {
	if n := utf8.RuneCountInString(p); n > MaxAssetPathLength {
		c.add(field, "must be at most %d characters (got %d)", MaxAssetPathLength, n)
		return
	}
	if strings.ContainsFunc(p, isControl) {
		c.add(field, "must not contain control characters")
		return
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			c.add(field, "%q must be segments separated by single '/', with no leading or trailing '/' and no '.' or '..' segment, such as campaigns/q4/brief.pdf", p)
			return
		}
	}
}

func isControl(r rune) bool { return r < 0x20 || r == 0x7f }

// ValidateAssetPlace checks the optional path, bucket and visibility of an
// asset update or list filter. An empty folder means the root folder.
func ValidateAssetPlace(path, bucket, visibility string) error {
	var c checker
	c.assetPlace(path, bucket, visibility)
	return c.err()
}

// ValidateFolder checks a folder filter; "" (the root folder) is valid.
func ValidateFolder(folder string) error {
	var c checker
	if folder != "" {
		c.assetPath("folder", folder)
	}
	return c.err()
}

// ValidBucketKey reports whether key has the bucket key format.
func ValidBucketKey(key string) bool { return bucketKeyRe.MatchString(key) }

// ValidJobID reports whether id has the job id format job_<32 hex digits>.
func ValidJobID(id string) bool { return jobIDRe.MatchString(id) }

// ValidAssetID reports whether id is a UUID.
func ValidAssetID(id string) bool { return uuidRe.MatchString(id) }

// MaxBucketNameLength is the longest bucket display name.
const MaxBucketNameLength = 64

// Validate checks an asset update: a UUID id and at least one of path,
// bucket and visibility.
func (u *AssetUpdate) Validate() error {
	var c checker
	if !ValidAssetID(u.ID) {
		c.add("id", "%q is not an asset id (a UUID, as printed by asset create or asset list)", u.ID)
	}
	if u.Path == nil && u.Bucket == "" && u.Visibility == "" {
		c.add("path", "give at least one of path, bucket and visibility")
	}
	path := ""
	if u.Path != nil {
		path = *u.Path
	}
	c.assetPlace(path, u.Bucket, u.Visibility)
	return c.err()
}

// Validate checks a bucket create: a name and an optional key.
func (b *BucketCreate) Validate() error {
	var c checker
	c.bucketName(b.Name)
	if b.Key != "" && !ValidBucketKey(b.Key) {
		c.add("key", "%q is not a bucket key: 1 to 63 of a-z, 0-9, '_' and '-', starting with a letter or digit", b.Key)
	}
	return c.err()
}

// Validate checks a bucket rename: a key and a new name.
func (b *BucketRename) Validate() error {
	var c checker
	if !ValidBucketKey(b.Key) {
		c.add("key", "%q is not a bucket key: 1 to 63 of a-z, 0-9, '_' and '-', starting with a letter or digit", b.Key)
	}
	c.bucketName(b.Name)
	return c.err()
}

// bucketName checks a display name as the server does after trimming spaces.
func (c *checker) bucketName(name string) {
	n := strings.TrimSpace(name)
	switch {
	case n == "":
		c.add("name", "is required")
	case utf8.RuneCountInString(n) > MaxBucketNameLength:
		c.add("name", "must be at most %d characters (got %d)", MaxBucketNameLength, utf8.RuneCountInString(n))
	case strings.ContainsFunc(n, isControl):
		c.add("name", "must not contain control characters")
	}
}

// Compliance enums and limits, as in the production spec.
var (
	ComplianceCountries = []string{"US", "GB", "UK", "FR", "GR"}
	CommunicationTypes  = []string{"PROMOTIONAL", "ACCOUNT_SERVICING", "SERVICING", "TRANSACTIONAL", "OPERATIONAL",
		"OPERATIONAL_TRANSACTIONAL", "RELATIONSHIP", "REGULATORY_NOTICE", "REGULATORY_LEGAL_NOTICE", "LEGAL_NOTICE",
		"DISCLOSURE_DRIVEN", "DISCLOSURE_DRIVEN_UPDATE"}
	Products = []string{"CREDIT_CARDS", "PERSONAL_LOAN", "PERSONAL_LINE_OF_CREDIT", "MORTGAGE", "MORTGAGE_REFINANCE",
		"HOME_LOAN", "HOME_EQUITY_LOAN", "HELOC", "CHECKING_ACCOUNT", "SAVINGS_ACCOUNT", "MONEY_MARKET",
		"CERTIFICATE_OF_DEPOSIT", "INVESTMENTS", "MUTUAL_FUNDS", "SECURITIES", "INSURANCE", "LIFE_INSURANCE", "AUTO_INSURANCE"}
	RiskTiers = []string{"Low", "Medium", "High"}
	// CreativeMimeTypes are the file types a creative check reads.
	CreativeMimeTypes = []string{"image/png", "image/jpeg", "image/webp", "application/pdf"}
)

const (
	MaxComplianceProducts    = 20
	MaxDisclosures           = 20
	MaxDisclosureLength      = 10000
	MaxDisclosureURLLength   = 2048
	MaxComplianceVariantText = 262144
	// MaxCreativeBytes is the largest file a creative check reads (10 MiB).
	MaxCreativeBytes = 10 << 20
	// SampleCreative is the assetId of the free sample creative check.
	SampleCreative = "sample-creative"
)

// Validate checks a text compliance request.
func (r *ComplianceRequest) Validate() error {
	var c checker
	c.oneOf("channel", r.Channel, Channels)
	c.complianceAccount(r.Account, true)
	c.touchpoints("variant", r.Channel, r.Variant)
	total, blank := 0, true
	for _, v := range r.Variant {
		total += utf8.RuneCountInString(v)
		if strings.TrimSpace(v) != "" {
			blank = false
		}
	}
	if len(r.Variant) > 0 && blank {
		c.add("variant", "needs at least one touchpoint that is not blank")
	}
	if total > MaxComplianceVariantText {
		c.add("variant", "must hold at most %d characters in all (got %d)", MaxComplianceVariantText, total)
	}
	c.complianceCommon(r.CommunicationType, r.Products, r.Disclosures)
	return c.err()
}

// Validate checks a creative compliance request.
func (r *ComplianceCreativeRequest) Validate() error {
	var c checker
	if r.AssetID != SampleCreative && !ValidAssetID(r.AssetID) {
		c.add("assetId", "%q is not an asset id (a UUID, as printed by asset create or asset list, or %s)", r.AssetID, SampleCreative)
	}
	c.oneOf("channel", r.Channel, DisplayChannels)
	c.complianceAccount(r.Account, false)
	c.complianceCommon(r.CommunicationType, r.Products, r.Disclosures)
	c.oneOf("minReportedTier", r.MinReportedTier, RiskTiers)
	return c.err()
}

// complianceAccount checks the account of a compliance check; the brand name
// is required only for text.
func (c *checker) complianceAccount(a ComplianceAccount, nameRequired bool) {
	if nameRequired || a.Name != "" {
		c.length("account.name", a.Name, 1, 256)
	}
	if a.Country == "" {
		c.add("account.country", "is required: one of %s", strings.Join(ComplianceCountries, ", "))
	}
	c.oneOf("account.country", a.Country, ComplianceCountries)
	c.oneOf("account.industry", a.Industry, Industries)
	if a.Language != "" && !languageRe.MatchString(a.Language) {
		c.add("account.language", "must be a lower-case language code without region, such as en or fr")
	}
}

// complianceCommon checks the fields text and creative checks share.
func (c *checker) complianceCommon(commType string, products []string, ds []ComplianceDisclosure) {
	c.oneOf("communicationType", commType, CommunicationTypes)
	if len(products) > MaxComplianceProducts {
		c.add("products", "must hold at most %d products (got %d)", MaxComplianceProducts, len(products))
	}
	for i, p := range products {
		if !slices.Contains(Products, p) {
			c.add(fmt.Sprintf("products[%d]", i), "%q is not one of %s", p, strings.Join(Products, ", "))
		}
	}
	if len(ds) > MaxDisclosures {
		c.add("disclosures", "must hold at most %d disclosures (got %d)", MaxDisclosures, len(ds))
	}
	for i, d := range ds {
		f := fmt.Sprintf("disclosures[%d]", i)
		c.length(f+".content", d.Content, 1, MaxDisclosureLength)
		if d.URL != "" {
			u, err := url.Parse(d.URL)
			if len(d.URL) > MaxDisclosureURLLength || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				c.add(f+".url", "must be an http or https URL with a host, at most %d characters", MaxDisclosureURLLength)
			}
		}
		for _, fd := range [][2]string{{"versionDate", d.VersionDate}, {"expiresAt", d.ExpiresAt}} {
			if _, err := time.Parse(time.DateOnly, fd[1]); fd[1] != "" && err != nil {
				c.add(f+"."+fd[0], "%q is not a date in the form YYYY-MM-DD", fd[1])
			}
		}
	}
}

// Emotion limits and the classifier versions.
const (
	MaxEmotionText     = 2000
	MaxEmotionTopK     = 15
	MaxEmotionMessages = 10
)

// EmotionVersions are the values of an emotions request's version.
var EmotionVersions = []string{"v1", "v2"}

// Validate checks an emotion detection request.
func (r *EmotionsRequest) Validate() error {
	var c checker
	c.emotionText("text", r.Text)
	if r.TopK != 0 && (r.TopK < 1 || r.TopK > MaxEmotionTopK) {
		c.add("topK", "must be 1 to %d (0 uses the server default, 5), got %d", MaxEmotionTopK, r.TopK)
	}
	if r.Threshold < 0 || r.Threshold > 1 {
		c.add("threshold", "must be 0 to 1, got %g", r.Threshold)
	}
	if (r.Industry == "") != (r.Channel == "") {
		c.add("industry", "send industry and channel together, or neither")
	}
	c.oneOf("industry", r.Industry, Industries)
	c.oneOf("channel", r.Channel, Channels)
	c.oneOf("version", r.Version, EmotionVersions)
	return c.err()
}

// Validate checks an emotion score request.
func (r *EmotionScoreRequest) Validate() error {
	var c checker
	if n := len(r.Messages); n < 1 || n > MaxEmotionMessages {
		c.add("messages", "must hold 1 to %d messages, got %d", MaxEmotionMessages, n)
	}
	for i, m := range r.Messages {
		c.emotionText(fmt.Sprintf("messages[%d]", i), m)
	}
	if r.Industry == "" {
		c.add("industry", "is required: one of %s", strings.Join(Industries, ", "))
	}
	if r.Channel == "" {
		c.add("channel", "is required: one of %s", strings.Join(Channels, ", "))
	}
	c.oneOf("industry", r.Industry, Industries)
	c.oneOf("channel", r.Channel, Channels)
	c.oneOf("version", r.Version, EmotionVersions)
	return c.err()
}

// emotionText checks a text of 1 to 2000 characters that is not blank.
func (c *checker) emotionText(field, s string) {
	n := utf8.RuneCountInString(s)
	switch {
	case strings.TrimSpace(s) == "":
		c.add(field, "is required and must not be blank")
	case n > MaxEmotionText:
		c.add(field, "must be at most %d characters (got %d)", MaxEmotionText, n)
	}
}

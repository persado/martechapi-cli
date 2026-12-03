package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// Account describes the brand the copy is for. It does not choose the billed
// account; the API key does.
type Account struct {
	Name     string `json:"name"`
	Industry string `json:"industry,omitempty"`
	Country  string `json:"country,omitempty"`
	Region   string `json:"region,omitempty"`
	Language string `json:"language,omitempty"`
	ParentID int    `json:"parentId,omitempty"`
}

// Touchpoints maps a touchpoint key (text, headline, body...) to its copy.
type Touchpoints map[string]string

// ScoreRequest is the body of POST /v1/score.
type ScoreRequest struct {
	PIICheck       bool          `json:"piiCheck,omitempty"`
	Channel        string        `json:"channel,omitempty"`
	DisplayChannel string        `json:"displayChannel,omitempty"`
	Account        Account       `json:"account"`
	Variants       []Touchpoints `json:"variants"`
}

// OptimizeRequest is the body of POST /v1/optimize.
type OptimizeRequest struct {
	PIICheck        bool           `json:"piiCheck,omitempty"`
	Channel         string         `json:"channel,omitempty"`
	DisplayChannel  string         `json:"displayChannel,omitempty"`
	Account         Account        `json:"account"`
	Generation      *Generation    `json:"generation,omitempty"`
	Variant         Touchpoints    `json:"variant"`
	Context         string         `json:"context,omitempty"`
	AlwaysUse       []string       `json:"alwaysUse,omitempty"`
	CharacterLimits map[string]int `json:"characterLimits,omitempty"`
}

// Generation holds the generation settings. ContentSeedingEnabled is always
// sent because the API requires it whenever generation is present.
type Generation struct {
	AssistantID           string `json:"assistantId,omitempty"`
	ContentSeedingEnabled *bool  `json:"contentSeedingEnabled"`
}

// CreateRequest is the body of POST /v1/create. Unlike optimize, channel has
// no default and there is no piiCheck: the server always checks the brief.
type CreateRequest struct {
	Channel         string         `json:"channel"`
	DisplayChannel  string         `json:"displayChannel,omitempty"`
	Account         Account        `json:"account"`
	Generation      *Generation    `json:"generation,omitempty"`
	Brief           CreateBrief    `json:"brief"`
	NumVariants     *int           `json:"numVariants,omitempty"`
	Scores          []string       `json:"scores,omitempty"`
	CampaignID      string         `json:"campaignId,omitempty"`
	Context         string         `json:"context,omitempty"`
	AlwaysUse       []string       `json:"alwaysUse,omitempty"`
	CharacterLimits map[string]int `json:"characterLimits,omitempty"`
}

// CreateBrief is what a create run writes about.
type CreateBrief struct {
	Offer string `json:"offer"`
}

// CreateResult is the result of a create job.
type CreateResult struct {
	Complete             bool            `json:"complete"`
	Brand                string          `json:"brand"`
	Industry             *string         `json:"industry"`
	Channel              string          `json:"channel"`
	DisplayChannel       *string         `json:"displayChannel"`
	ComplianceApplicable bool            `json:"complianceApplicable"`
	CampaignID           string          `json:"campaignId"`
	Notice               *Notice         `json:"notice"`
	Variants             []CreateVariant `json:"variants"`
}

// CreateVariant is one generated variant. Performance and Compliance are
// present only when the request listed them in scores.
type CreateVariant struct {
	VariantID   string             `json:"variantId"`
	Rank        int                `json:"rank"`
	Touchpoints OrderedTouchpoints `json:"touchpoints"`
	Performance *int               `json:"performance"`
	Compliance  *Compliance        `json:"compliance"`
}

// TouchpointText is one touchpoint key and its copy.
type TouchpointText struct {
	Key, Text string
}

// OrderedTouchpoints keeps the touchpoints in the order the server sent them,
// which is the channel's declared order.
type OrderedTouchpoints []TouchpointText

// UnmarshalJSON decodes a JSON object of strings, keeping its key order.
func (o *OrderedTouchpoints) UnmarshalJSON(b []byte) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return errors.New("touchpoints: want a JSON object")
	}
	*o = nil
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		var text string
		if err := dec.Decode(&text); err != nil {
			return fmt.Errorf("touchpoints.%v: %w", t, err)
		}
		*o = append(*o, TouchpointText{Key: t.(string), Text: text})
	}
	return nil
}

// PerformanceRequest is the body of POST /v1/performance.
type PerformanceRequest struct {
	PIICheck       bool          `json:"piiCheck,omitempty"`
	Channel        string        `json:"channel,omitempty"`
	DisplayChannel string        `json:"displayChannel,omitempty"`
	Account        Account       `json:"account"`
	Variants       []Touchpoints `json:"variants"`
}

// UpliftRequest is the body of POST /v1/uplift.
type UpliftRequest struct {
	PIICheck           bool        `json:"piiCheck,omitempty"`
	Channel            string      `json:"channel,omitempty"`
	DisplayChannel     string      `json:"displayChannel,omitempty"`
	Account            Account     `json:"account"`
	Variant            Touchpoints `json:"variant"`
	ResponseCategories []string    `json:"responseCategories,omitempty"`
}

// Job statuses.
const (
	JobRunning   = "running"
	JobCompleted = "completed"
	JobFailed    = "failed"
)

// Job is a score or optimize run.
type Job struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Status    string    `json:"status"`
	CreatedAt string    `json:"createdAt"`
	UpdatedAt string    `json:"updatedAt"`
	ExpiresAt string    `json:"expiresAt"`
	Result    *Result   `json:"result"`
	Error     *JobError `json:"error"`
	// Creative is the result of a compliance_creative job; Result is nil then.
	Creative *ComplianceCreativeResult `json:"-"`
	// Create is the result of a create job; Result is nil then.
	Create *CreateResult `json:"-"`
}

// Job kinds whose result is not a Result.
const (
	JobKindCreate     = "create"
	JobKindCompliance = "compliance_creative"
)

// UnmarshalJSON decodes result by kind: compliance_creative into Creative,
// create into Create, anything else into Result.
func (j *Job) UnmarshalJSON(b []byte) error {
	type plain Job
	var aux struct {
		plain
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	*j = Job(aux.plain)
	if len(aux.Result) == 0 || string(aux.Result) == "null" {
		return nil
	}
	switch j.Kind {
	case JobKindCompliance:
		return json.Unmarshal(aux.Result, &j.Creative)
	case JobKindCreate:
		return json.Unmarshal(aux.Result, &j.Create)
	}
	return json.Unmarshal(aux.Result, &j.Result)
}

// Done reports whether the job has finished, successfully or not.
func (j *Job) Done() bool { return j.Status == JobCompleted || j.Status == JobFailed }

// JobError says why a job failed.
type JobError struct {
	Code       string   `json:"code"`
	Message    string   `json:"message"`
	Categories []string `json:"categories"`
}

// Result is the latest snapshot of a job's output.
type Result struct {
	Complete             bool      `json:"complete"`
	Brand                string    `json:"brand"`
	Industry             *string   `json:"industry"`
	Channel              string    `json:"channel"`
	DisplayChannel       *string   `json:"displayChannel"`
	ComplianceApplicable bool      `json:"complianceApplicable"`
	Variants             []Variant `json:"variants"`
	Control              *Variant  `json:"control"`
	Alternatives         []Variant `json:"alternatives"`
	Notice               *Notice   `json:"notice"`
}

// Variant is one scored piece of copy. A nil score is not available.
type Variant struct {
	Index           *int              `json:"index"`
	Rank            *int              `json:"rank"`
	Touchpoints     map[string]string `json:"touchpoints"`
	Text            string            `json:"text"`
	Performance     *int              `json:"performance"`
	PerformanceBand *string           `json:"performanceBand"`
	Compliance      *Compliance       `json:"compliance"`
	Emotions        []string          `json:"emotions"`
	Descriptors     []string          `json:"descriptors"`
	// WordAttribution lists the words that moved the score, per touchpoint.
	// When it is null, WordAttributionState says why (none or unavailable).
	WordAttribution      []WordAttribution `json:"wordAttribution"`
	WordAttributionState string            `json:"wordAttributionState"`
}

// WordAttribution is the picked words of one touchpoint.
type WordAttribution struct {
	Touchpoint string             `json:"touchpoint"`
	Words      []WordContribution `json:"words"`
}

// WordContribution is one word that raised or lowered a score.
type WordContribution struct {
	Word     string `json:"word"`
	Polarity string `json:"polarity"`
	Strength string `json:"strength"`
}

// Compliance is a variant's compliance check.
type Compliance struct {
	Risk    string  `json:"risk"`
	State   string  `json:"state"`
	Summary *string `json:"summary"`
	Issues  []struct {
		Risk        *string `json:"risk"`
		Description *string `json:"description"`
		Regulation  *string `json:"regulation"`
	} `json:"issues"`
}

// Notice says why a run ended as it did.
type Notice struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PerformanceResponse is the answer of POST /v1/performance.
type PerformanceResponse struct {
	Model            string              `json:"model"`
	ResolvedLanguage string              `json:"resolvedLanguage"`
	LocaleSource     string              `json:"localeSource"`
	ClientModel      bool                `json:"clientModel"`
	Results          []PerformanceResult `json:"results"`
	Notice           *Notice             `json:"notice"`
}

// PerformanceResult is the prediction for one variant.
type PerformanceResult struct {
	Text        string   `json:"text"`
	Performance *float64 `json:"performance"`
	Model       string   `json:"model"`
}

// UpliftResponse is the answer of POST /v1/uplift.
type UpliftResponse struct {
	Performance     *float64     `json:"performance"`
	Potential       *float64     `json:"potential"`
	AtPotential     bool         `json:"atPotential"`
	Resolution      *string      `json:"resolution"`
	ChannelCategory *string      `json:"channelCategory"`
	Vertical        *string      `json:"vertical"`
	Uplift          []UpliftItem `json:"uplift"`
	Notice          *Notice      `json:"notice"`
}

// UpliftItem is the projected uplift for one response category, in percent.
type UpliftItem struct {
	Category            string   `json:"category"`
	VsIndustryToday     *float64 `json:"vsIndustryToday"`
	VsIndustryProjected *float64 `json:"vsIndustryProjected"`
	Total               *float64 `json:"total"`
	Unavailable         *string  `json:"unavailable"`
}

// KeyLabel is a catalogue entry.
type KeyLabel struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// Catalogue lists the values the run endpoints accept.
type Catalogue struct {
	DefaultChannel string `json:"defaultChannel"`
	Channels       []struct {
		Key         string     `json:"key"`
		Label       string     `json:"label"`
		Touchpoints []KeyLabel `json:"touchpoints"`
	} `json:"channels"`
	DisplayChannels []KeyLabel `json:"displayChannels"`
	Industries      []KeyLabel `json:"industries"`
	Limits          struct {
		MaxBodyBytes        int `json:"maxBodyBytes"`
		MaxTouchpointLength int `json:"maxTouchpointLength"`
		MaxScoreVariants    int `json:"maxScoreVariants"`
		MaxWaitSeconds      int `json:"maxWaitSeconds"`
		// Create is present only where creation from a brief is switched on.
		Create *struct {
			MinVariants        int `json:"minVariants"`
			MaxVariants        int `json:"maxVariants"`
			DefaultVariants    int `json:"defaultVariants"`
			MaxBriefChars      int `json:"maxBriefChars"`
			MaxCampaignIDChars int `json:"maxCampaignIdChars"`
		} `json:"create"`
	} `json:"limits"`
}

// VersionInfo is the answer of GET /version.
type VersionInfo struct {
	Version     string `json:"version"`
	Commit      string `json:"commit"`
	BuildTime   string `json:"buildTime"`
	SpecDate    string `json:"specDate"`
	Environment string `json:"environment"`
}

// AssetMetadata is the metadata part of POST /v1/asset/create.
type AssetMetadata struct {
	Filename      string            `json:"filename"`
	MimeType      string            `json:"mimeType"`
	Length        int64             `json:"length"`
	ExpiresInDays int               `json:"expiresInDays,omitempty"`
	Owner         string            `json:"owner,omitempty"`
	Attributes    map[string]string `json:"attributes,omitempty"`
	Path          string            `json:"path,omitempty"`
	Bucket        string            `json:"bucket,omitempty"`
	Visibility    string            `json:"visibility,omitempty"`
}

// Asset is one stored file.
type Asset struct {
	ID         string            `json:"id"`
	Filename   string            `json:"filename"`
	MimeType   string            `json:"mimeType"`
	Size       int64             `json:"size"`
	Version    int               `json:"version"`
	CreatedAt  string            `json:"createdAt"`
	ExpiresAt  string            `json:"expiresAt"`
	Attributes map[string]string `json:"attributes"`
	Path       string            `json:"path"`
	Bucket     string            `json:"bucket"`
	Visibility string            `json:"visibility"`
	Permalink  *string           `json:"permalink"`
}

// AssetList is one page of GET /v1/asset/list.
type AssetList struct {
	Assets     []Asset `json:"assets"`
	NextCursor string  `json:"nextCursor,omitempty"`
}

// AssetURL is the answer of GET /v1/asset/retrieve without streaming.
type AssetURL struct {
	ID           string  `json:"id"`
	URL          string  `json:"url"`
	URLExpiresAt string  `json:"urlExpiresAt"`
	Filename     string  `json:"filename"`
	MimeType     string  `json:"mimeType"`
	Size         int64   `json:"size"`
	Version      int     `json:"version"`
	ExpiresAt    string  `json:"expiresAt"`
	Path         string  `json:"path"`
	Bucket       string  `json:"bucket"`
	Visibility   string  `json:"visibility"`
	Permalink    *string `json:"permalink"`
}

// AssetUpdate is the body of POST /v1/asset/update. A nil Path keeps the
// path; a pointer to "" moves the asset to the root folder.
type AssetUpdate struct {
	ID         string  `json:"id"`
	Path       *string `json:"path,omitempty"`
	Bucket     string  `json:"bucket,omitempty"`
	Visibility string  `json:"visibility,omitempty"`
}

// AssetDeleted is the answer of POST /v1/asset/delete.
type AssetDeleted struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

// Bucket is one bucket of the key owner.
type Bucket struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	System bool   `json:"system"`
}

// BucketList is the answer of GET /v1/asset/buckets.
type BucketList struct {
	Buckets        []Bucket `json:"buckets"`
	MaxUserBuckets int      `json:"maxUserBuckets"`
}

// BucketCreate is the body of POST /v1/asset/buckets/create. Without Key the
// server derives one from Name.
type BucketCreate struct {
	Name string `json:"name"`
	Key  string `json:"key,omitempty"`
}

// BucketRename is the body of POST /v1/asset/buckets/rename.
type BucketRename struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// BucketDeleted is the answer of POST /v1/asset/buckets/delete.
type BucketDeleted struct {
	Key     string `json:"key"`
	Deleted bool   `json:"deleted"`
}

// ComplianceAccount is the brand and market a compliance check is for. Name
// is required by the text check and optional for a creative.
type ComplianceAccount struct {
	Name     string `json:"name,omitempty"`
	Country  string `json:"country"`
	Industry string `json:"industry,omitempty"`
	Language string `json:"language,omitempty"`
}

// ComplianceDisclosure is a disclosure that accompanies the copy.
type ComplianceDisclosure struct {
	Content     string `json:"content"`
	URL         string `json:"url,omitempty"`
	VersionDate string `json:"versionDate,omitempty"`
	ExpiresAt   string `json:"expiresAt,omitempty"`
}

// ComplianceRequest is the body of POST /v1/compliance.
type ComplianceRequest struct {
	Channel           string                 `json:"channel,omitempty"`
	Account           ComplianceAccount      `json:"account"`
	Variant           Touchpoints            `json:"variant"`
	CommunicationType string                 `json:"communicationType,omitempty"`
	Products          []string               `json:"products,omitempty"`
	Disclosures       []ComplianceDisclosure `json:"disclosures,omitempty"`
	IsPrescreened     *bool                  `json:"isPrescreened,omitempty"`
	PIICheck          bool                   `json:"piiCheck,omitempty"`
}

// ComplianceCreativeRequest is the body of POST /v1/compliance/creative.
type ComplianceCreativeRequest struct {
	AssetID           string                 `json:"assetId"`
	Channel           string                 `json:"channel,omitempty"`
	Account           ComplianceAccount      `json:"account"`
	CommunicationType string                 `json:"communicationType,omitempty"`
	Products          []string               `json:"products,omitempty"`
	Disclosures       []ComplianceDisclosure `json:"disclosures,omitempty"`
	IsPrescreened     *bool                  `json:"isPrescreened,omitempty"`
	MinReportedTier   string                 `json:"minReportedTier,omitempty"`
	PIICheck          bool                   `json:"piiCheck,omitempty"`
}

// ComplianceReminder is a verification step; it is not a finding.
type ComplianceReminder struct {
	Regulation  string `json:"regulation"`
	DisplayName string `json:"displayName"`
	Message     string `json:"message"`
}

// ComplianceFinding is one flagged regulation of a text check.
type ComplianceFinding struct {
	Regulation  string   `json:"regulation"`
	DisplayName string   `json:"displayName"`
	RiskLevel   *string  `json:"riskLevel"`
	Rationale   *string  `json:"rationale"`
	Content     []string `json:"content"`
}

// ComplianceResponse is the answer of POST /v1/compliance.
type ComplianceResponse struct {
	Channel           string               `json:"channel"`
	Country           string               `json:"country"`
	RiskLevel         string               `json:"riskLevel"`
	Assessment        string               `json:"assessment"`
	Findings          []ComplianceFinding  `json:"findings"`
	RegulationsStatus map[string]string    `json:"regulationsStatus"`
	Reminders         []ComplianceReminder `json:"reminders"`
	Notice            *Notice              `json:"notice"`
}

// CreativeFinding is one regulation issue of a creative check.
type CreativeFinding struct {
	ObservationID      string  `json:"observationId"`
	ObservationSummary string  `json:"observationSummary"`
	ContentAtIssue     string  `json:"contentAtIssue"`
	Regulation         string  `json:"regulation"`
	DisplayName        string  `json:"displayName"`
	Citation           string  `json:"citation"`
	Description        string  `json:"description"`
	RiskLevel          *string `json:"riskLevel"`
	RiskScore          *int    `json:"riskScore"`
	Content            string  `json:"content"`
}

// RecommendedDisclosure is a disclosure to add.
type RecommendedDisclosure struct {
	Text      string   `json:"text"`
	AppliesTo []string `json:"appliesTo"`
}

// ExtractedDisclosure is disclosure text read from the creative.
type ExtractedDisclosure struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Location string `json:"location"`
}

// FinePrint is what the check read about the fine print.
type FinePrint struct {
	Present    bool   `json:"present"`
	Legibility string `json:"legibility"`
	Location   string `json:"location"`
	Notes      string `json:"notes"`
}

// DetectedMetadata is what the check read from the creative, as display text.
type DetectedMetadata struct {
	Brand             string    `json:"brand"`
	Company           string    `json:"company"`
	Industry          string    `json:"industry"`
	Language          string    `json:"language"`
	Channel           string    `json:"channel"`
	Products          []string  `json:"products"`
	CommunicationType string    `json:"communicationType"`
	Country           string    `json:"country"`
	IsPrescreened     *bool     `json:"isPrescreened"`
	FinePrint         FinePrint `json:"finePrint"`
}

// ComplianceCreativeResult is the result of a compliance_creative job.
type ComplianceCreativeResult struct {
	Complete               bool                    `json:"complete"`
	AssetID                string                  `json:"assetId"`
	Channel                *string                 `json:"channel"`
	RiskLevel              string                  `json:"riskLevel"`
	RiskScore              *int                    `json:"riskScore"`
	Explanation            string                  `json:"explanation"`
	Findings               []CreativeFinding       `json:"findings"`
	RecommendedDisclosures []RecommendedDisclosure `json:"recommendedDisclosures"`
	RegulationsStatus      map[string]string       `json:"regulationsStatus"`
	ExtractedMarketingCopy []string                `json:"extractedMarketingCopy"`
	ExtractedDisclosures   []ExtractedDisclosure   `json:"extractedDisclosures"`
	Detected               *DetectedMetadata       `json:"detected"`
	Reminders              []ComplianceReminder    `json:"reminders"`
	Notice                 *Notice                 `json:"notice"`
}

// EmotionsRequest is the body of POST /v1/emotions. Zero TopK and Threshold
// use the server defaults (5 and 0).
type EmotionsRequest struct {
	Text      string  `json:"text"`
	TopK      int     `json:"topK,omitempty"`
	Threshold float64 `json:"threshold,omitempty"`
	Industry  string  `json:"industry,omitempty"`
	Channel   string  `json:"channel,omitempty"`
	Version   string  `json:"version,omitempty"`
	PIICheck  bool    `json:"piiCheck,omitempty"`
}

// EmotionItem is one detected emotion. The performance fields are nil without
// industry and channel, or when the pair has no benchmark row.
type EmotionItem struct {
	Emotion         string   `json:"emotion"`
	Family          *string  `json:"family"`
	Confidence      float64  `json:"confidence"`
	Description     string   `json:"description"`
	PerformanceLift *float64 `json:"performanceLift"`
	WinRate         *float64 `json:"winRate"`
	Benchmark       *string  `json:"benchmark"`
}

// EmotionsResponse is the answer of POST /v1/emotions.
type EmotionsResponse struct {
	Version  string        `json:"version"`
	Emotions []EmotionItem `json:"emotions"`
	Notice   *Notice       `json:"notice"`
}

// EmotionFamily is one family of the emotion taxonomy.
type EmotionFamily struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Emotions    []string `json:"emotions"`
}

// EmotionDefinition is one emotion of the taxonomy.
type EmotionDefinition struct {
	Emotion          string   `json:"emotion"`
	Family           string   `json:"family"`
	Definition       string   `json:"definition"`
	Cues             []string `json:"cues"`
	PerformanceNotes []string `json:"performanceNotes"`
}

// EmotionTaxonomy is the answer of GET /v1/emotions.
type EmotionTaxonomy struct {
	Families []EmotionFamily     `json:"families"`
	Emotions []EmotionDefinition `json:"emotions"`
}

// EmotionScoreRequest is the body of POST /v1/emotions/score.
type EmotionScoreRequest struct {
	Messages []string `json:"messages"`
	Industry string   `json:"industry"`
	Channel  string   `json:"channel"`
	Version  string   `json:"version,omitempty"`
	PIICheck bool     `json:"piiCheck,omitempty"`
}

// EmotionScoreItem scores one message; the scores are nil when none of its
// emotions has a benchmark row.
type EmotionScoreItem struct {
	Text         string   `json:"text"`
	EmotionScore *float64 `json:"emotionScore"`
	WinRateScore *float64 `json:"winRateScore"`
	Coverage     float64  `json:"coverage"`
	Benchmark    *string  `json:"benchmark"`
	TopEmotion   string   `json:"topEmotion"`
	Confidence   float64  `json:"confidence"`
}

// EmotionScoreResponse is the answer of POST /v1/emotions/score.
type EmotionScoreResponse struct {
	Industry string             `json:"industry"`
	Channel  string             `json:"channel"`
	Version  string             `json:"version"`
	Results  []EmotionScoreItem `json:"results"`
	Notice   *Notice            `json:"notice"`
}

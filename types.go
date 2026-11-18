package anandfactory

import "time"

type Product struct {
	ID                 string           `json:"id"`
	OrgID              string           `json:"org_id"`
	Name               string           `json:"name"`
	LogoPath           string           `json:"logo_path,omitempty"`
	PersistentIDSource string           `json:"persistent_id_source"`
	SerialPrefix       string           `json:"serial_prefix"`
	ActivationMode     string           `json:"activation_mode"`
	HardwareIDSchema   []HardwareIDField `json:"hardware_id_schema"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
}

type HardwareIDField struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Required bool   `json:"required"`
	Type     string `json:"type"`
}

type ProductDetail struct {
	Product       *Product `json:"product"`
	RevisionCount int      `json:"revision_count"`
	StationCount  int      `json:"station_count"`
}

type Revision struct {
	ID        string    `json:"id"`
	ProductID string    `json:"product_id"`
	Name      string    `json:"name"`
	Stage     string    `json:"stage"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Program struct {
	ID         string    `json:"id"`
	ProductID  string    `json:"product_id"`
	RevisionID string    `json:"revision_id,omitempty"`
	Name       string    `json:"name"`
	BuildCmd   string    `json:"build_cmd"`
	RepoURL    string    `json:"repo_url,omitempty"`
	RepoRef    string    `json:"repo_ref,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Release struct {
	ID         string    `json:"id"`
	ProgramID  string    `json:"program_id"`
	Version    string    `json:"version"`
	Notes      string    `json:"notes,omitempty"`
	BuildRef   string    `json:"build_ref,omitempty"`
	GitCommit  string    `json:"git_commit,omitempty"`
	AppHash    string    `json:"app_hash,omitempty"`
	NetHash    string    `json:"net_hash,omitempty"`
	Status     string    `json:"status"`
	SourcePath string    `json:"source_path,omitempty"`
	BinaryPath string    `json:"binary_path,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Station struct {
	ID        string    `json:"id"`
	OrgID     string    `json:"org_id"`
	Location  string    `json:"location"`
	Operator  string    `json:"operator"`
	Purpose   string    `json:"purpose"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type StationDetail struct {
	Station          *Station           `json:"station"`
	Products         []StationRef       `json:"products"`
	Revisions        []StationRef       `json:"revisions"`
	Programs         []StationRef       `json:"programs"`
	Token            string             `json:"token,omitempty"`
	UploadTokenPlain string             `json:"upload_token,omitempty"`
}

type StationRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TestRun struct {
	RunID            string    `json:"run_id"`
	StationID        string    `json:"station_id"`
	ProductID        string    `json:"product_id"`
	RevisionID       string    `json:"revision_id"`
	ProgramID        string    `json:"program_id"`
	ProgramReleaseID string    `json:"program_release_id"`
	DeviceID         string    `json:"device_id"`
	Serial           string    `json:"serial,omitempty"`
	Stage            string    `json:"stage,omitempty"`
	Verdict          string    `json:"verdict"`
	Passed           int       `json:"passed"`
	Failed           int       `json:"failed"`
	Skipped          int       `json:"skipped"`
	Total            int       `json:"total"`
	ElapsedS         float64   `json:"elapsed_s"`
	HasReport        bool      `json:"has_report"`
	ErrorDetail      string    `json:"error_detail,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type Device struct {
	ID               string            `json:"id"`
	PersistentID     string            `json:"persistent_id"`
	PersistentIDType string            `json:"persistent_id_type"`
	Serial           string            `json:"serial,omitempty"`
	ActivationCode   string            `json:"activation_code,omitempty"`
	ProductID        string            `json:"product_id"`
	RevisionID       string            `json:"revision_id"`
	Status           string            `json:"status"`
	HardwareIDs      map[string]string `json:"hardware_ids"`
	ProvisionedBy    string            `json:"provisioned_by"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

type Org struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	LogoPath  string    `json:"logo_path,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Role struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Capabilities []string `json:"capabilities"`
	IsSystem     bool     `json:"is_system"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type RevisionFile struct {
	ID          uint      `json:"id"`
	RevisionID  string    `json:"revision_id"`
	Category    string    `json:"category"`
	FileName    string    `json:"file_name"`
	FilePath    string    `json:"file_path"`
	FileSize    int64     `json:"file_size"`
	Part        string    `json:"part,omitempty"`
	Phase       string    `json:"phase,omitempty"`
	Description string    `json:"description,omitempty"`
	ContentHash string    `json:"content_hash,omitempty"`
	Version     int       `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
}

type FileDownloadLog struct {
	ID       uint      `json:"id"`
	FileID   uint      `json:"file_id"`
	FileName string    `json:"file_name"`
	ActorID  string    `json:"actor_id"`
	At       time.Time `json:"downloaded_at"`
}

type RevisionPatch struct {
	ID         string    `json:"id"`
	RevisionID string    `json:"revision_id"`
	Version    int       `json:"version"`
	ParentID   string    `json:"parent_id,omitempty"`
	Subject    string    `json:"subject"`
	Body       string    `json:"body,omitempty"`
	AuthorID   string    `json:"author_id"`
	AuthorName string    `json:"author_name,omitempty"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type PatchFile struct {
	ID             uint      `json:"id"`
	PatchID        string    `json:"patch_id"`
	FileName       string    `json:"file_name"`
	Category       string    `json:"category"`
	FileSize       int64     `json:"file_size"`
	ReplacesFileID *uint     `json:"replaces_file_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type PatchComment struct {
	ID         uint      `json:"id"`
	PatchID    string    `json:"patch_id"`
	AuthorID   string    `json:"author_id"`
	AuthorName string    `json:"author_name,omitempty"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}

type Stats struct {
	Stations        int  `json:"stations"`
	ProgramReleases int  `json:"program_releases"`
	TestRuns        int  `json:"test_runs"`
	Passed          int  `json:"passed"`
	Failed          int  `json:"failed"`
	Products        int  `json:"products"`
	Orgs            int  `json:"orgs,omitempty"`
	OrgID           string `json:"org_id,omitempty"`
	IsAdmin         bool `json:"is_admin,omitempty"`
}

type ProductAccess struct {
	ProductID string `json:"product_id"`
	OrgID     string `json:"org_id"`
	RoleID    string `json:"role_id"`
	Role      *Role  `json:"role,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type StationAccess struct {
	StationID string `json:"station_id"`
	OrgID     string `json:"org_id"`
	RoleID    string `json:"role_id"`
	Role      *Role  `json:"role,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type PatchSet struct {
	ID        string    `json:"id"`
	ProgramID string    `json:"program_id"`
	StationID string    `json:"station_id,omitempty"`
	Author    string    `json:"author,omitempty"`
	Message   string    `json:"message,omitempty"`
	Count     int       `json:"count"`
	CreatedAt time.Time `json:"created_at"`
}

type Identity struct {
	TokenType    string `json:"token_type"`
	TokenPrefix  string `json:"token_prefix"`
	OrgID        string `json:"org_id,omitempty"`
	OrgName      string `json:"org_name,omitempty"`
	AdminID      string `json:"admin_id,omitempty"`
	AdminName    string `json:"admin_name,omitempty"`
	Email        string `json:"email,omitempty"`
	EmailVerified bool  `json:"email_verified,omitempty"`
}

type BuildConfig struct {
	Station  map[string]any `json:"station"`
	Programs []map[string]any `json:"programs"`
}

type ProvisionResult struct {
	Device         *Device  `json:"device"`
	Created        bool     `json:"created"`
	Serial         string   `json:"serial,omitempty"`
	ActivationCode string   `json:"activation_code,omitempty"`
	Warnings       []string `json:"warnings,omitempty"`
}

type CalibrationCircle struct {
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Radius     float64 `json:"radius"`
	Confidence float64 `json:"confidence"`
}

type CalibrationParams struct {
	CenterX        float64 `json:"center_x"`
	CenterY        float64 `json:"center_y"`
	BoardRadiusPx  float64 `json:"board_radius_px"`
	DiameterMM     float64 `json:"board_diameter_mm"`
	ScaleMMPerPx   float64 `json:"scale_mm_per_px"`
	CannyThreshold int     `json:"canny_threshold"`
	AccumThreshold int     `json:"accum_threshold"`
	ImageW         int     `json:"image_w"`
	ImageH         int     `json:"image_h"`
}

type CalibrationResult struct {
	Circles     []CalibrationCircle `json:"circles"`
	Calibration CalibrationParams   `json:"calibration"`
	LatencyMs   int                 `json:"latency_ms"`
}

type ServiceKey struct {
	ID        string  `json:"id"`
	OrgID     string  `json:"org_id"`
	ProgramID string  `json:"program_id"`
	Name      string  `json:"name"`
	KeyPrefix string  `json:"key_prefix"`
	ExpiresAt *string `json:"expires_at,omitempty"`
	Revoked   bool    `json:"revoked"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

type ServiceKeyCreateResponse struct {
	Key     string     `json:"key"`
	Details ServiceKey `json:"details"`
	Warning string     `json:"warning"`
}

type ServiceSession struct {
	SessionToken string `json:"session_token"`
	Service      string `json:"service"`
	Endpoint     string `json:"endpoint"`
	ExpiresAt    string `json:"expires_at"`
	Device       struct {
		ID     string `json:"id"`
		Serial string `json:"serial"`
	} `json:"device"`
	Usage map[string]any `json:"usage,omitempty"`
}

type ServiceLimitBundle struct {
	ID        string             `json:"id"`
	OrgID     string             `json:"org_id"`
	ProgramID string             `json:"program_id,omitempty"`
	Name      string             `json:"name"`
	Rules     []ServiceLimitRule `json:"rules,omitempty"`
	CreatedAt string             `json:"created_at"`
	UpdatedAt string             `json:"updated_at"`
}

type ServiceLimitRule struct {
	ID             string `json:"id"`
	BundleID       string `json:"bundle_id"`
	Service        string `json:"service"`
	RequestsPerDay int    `json:"requests_per_day"`
	TokensPerMonth int    `json:"tokens_per_month"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type DeviceUsage struct {
	DeviceID string               `json:"device_id"`
	Bundle   string               `json:"bundle,omitempty"`
	BundleID string               `json:"bundle_id,omitempty"`
	Services []DeviceServiceUsage `json:"services"`
}

type DeviceServiceUsage struct {
	Service                string `json:"service"`
	TodayRequests          int    `json:"today_requests"`
	TodayTokens            int    `json:"today_tokens"`
	MonthTokens            int    `json:"month_tokens"`
	LimitRequestsPerDay    int    `json:"limit_requests_per_day,omitempty"`
	LimitTokensPerMonth    int    `json:"limit_tokens_per_month,omitempty"`
	RequestsRemainingToday int    `json:"requests_remaining_today,omitempty"`
	TokensRemainingMonth   int    `json:"tokens_remaining_month,omitempty"`
}

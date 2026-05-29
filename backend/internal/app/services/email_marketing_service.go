package services

import (
	"context"
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	netmail "net/mail"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"github.com/clarkzhu2020/aidecms/pkg/database"
	"github.com/clarkzhu2020/aidecms/pkg/mail"
	"golang.org/x/net/html"
	"golang.org/x/net/publicsuffix"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	marketingLeadCrawlDepth = 2
	marketingLeadMaxPages   = 300
	marketingLeadPageBytes  = 2 << 20
	marketingLeadCSVDir     = "public/marketing"
	marketingLeadCSVLatest  = "public/marketing/email-leads-latest.csv"
)

type EmailMarketingService struct {
	db          *gorm.DB
	mailService *mail.MailService
	jobs        map[string]*LeadDiscoveryJob
	jobsMu      sync.RWMutex
}

type LeadInput struct {
	Email         string `json:"email"`
	Name          string `json:"name"`
	Company       string `json:"company"`
	Source        string `json:"source"`
	SourceURL     string `json:"source_url"`
	Tags          string `json:"tags"`
	ConsentStatus string `json:"consent_status"`
}

type CampaignInput struct {
	Name        string `json:"name"`
	Subject     string `json:"subject"`
	PreviewText string `json:"preview_text"`
	BodyText    string `json:"body_text"`
	BodyHTML    string `json:"body_html"`
	TargetTags  string `json:"target_tags"`
}

type SendResult struct {
	Total   int `json:"total"`
	Sent    int `json:"sent"`
	Skipped int `json:"skipped"`
	Failed  int `json:"failed"`
}

type marketingCrawlTarget struct {
	u     *url.URL
	depth int
}

type marketingCrawlResult struct {
	target marketingCrawlTarget
	body   string
	err    error
}

type LeadDiscoveryProgress struct {
	Status       string                 `json:"status"`
	Progress     int                    `json:"progress"`
	PagesScanned int                    `json:"pages_scanned"`
	PagesQueued  int                    `json:"pages_queued"`
	FoundCount   int                    `json:"found_count"`
	Limit        int                    `json:"limit"`
	MaxPages     int                    `json:"max_pages"`
	WorkerCount  int                    `json:"worker_count"`
	CurrentURL   string                 `json:"current_url"`
	CurrentDepth int                    `json:"current_depth"`
	CSVPath      string                 `json:"csv_path,omitempty"`
	CSVURL       string                 `json:"csv_url,omitempty"`
	Error        string                 `json:"error,omitempty"`
	Leads        []models.MarketingLead `json:"leads,omitempty"`
}

type LeadDiscoveryJob struct {
	ID        string
	SeedURLs  []string
	Tags      string
	Limit     int
	CreatedAt time.Time
	mu        sync.RWMutex
	progress  LeadDiscoveryProgress
}

func (j *LeadDiscoveryJob) Snapshot() LeadDiscoveryProgress {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.progress
}

func (j *LeadDiscoveryJob) update(mutator func(*LeadDiscoveryProgress)) {
	j.mu.Lock()
	defer j.mu.Unlock()
	mutator(&j.progress)
}

func NewEmailMarketingService(mailService *mail.MailService) *EmailMarketingService {
	return &EmailMarketingService{db: database.GetDB(), mailService: mailService, jobs: map[string]*LeadDiscoveryJob{}}
}

func (s *EmailMarketingService) DiscoverLeads(ctx context.Context, seedURLs []string, tags string, limit int) ([]models.MarketingLead, error) {
	if err := s.ClearLeadPool(ctx); err != nil {
		return nil, err
	}
	leads, _, err := s.discoverLeads(ctx, seedURLs, tags, limit, nil)
	return leads, err
}

func (s *EmailMarketingService) StartDiscoverLeadsJob(seedURLs []string, tags string, limit int) (*LeadDiscoveryJob, error) {
	if len(seedURLs) == 0 {
		return nil, fmt.Errorf("seed_urls is required")
	}
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	if err := s.ClearLeadPool(context.Background()); err != nil {
		return nil, err
	}
	id := randomToken()
	workerCount := marketingLeadWorkerCount()
	job := &LeadDiscoveryJob{
		ID:        id,
		SeedURLs:  append([]string(nil), seedURLs...),
		Tags:      tags,
		Limit:     limit,
		CreatedAt: time.Now(),
		progress: LeadDiscoveryProgress{
			Status:       "running",
			Progress:     1,
			Limit:        limit,
			MaxPages:     marketingLeadMaxPages,
			WorkerCount:  workerCount,
			PagesQueued:  len(seedURLs),
			PagesScanned: 0,
			FoundCount:   0,
		},
	}
	s.jobsMu.Lock()
	s.jobs[id] = job
	s.jobsMu.Unlock()

	go func() {
		leads, csvPath, err := s.discoverLeads(context.Background(), seedURLs, tags, limit, func(progress LeadDiscoveryProgress) {
			job.update(func(current *LeadDiscoveryProgress) {
				progress.Status = "running"
				*current = progress
			})
		})
		job.update(func(progress *LeadDiscoveryProgress) {
			progress.CurrentURL = ""
			progress.Progress = 100
			if err != nil {
				progress.Status = "failed"
				progress.Error = err.Error()
				return
			}
			progress.Status = "completed"
			progress.FoundCount = len(leads)
			progress.Leads = leads
			progress.CSVPath = csvPath
			progress.CSVURL = marketingCSVURL(csvPath)
		})
	}()
	return job, nil
}

func (s *EmailMarketingService) GetDiscoverLeadsJob(id string) (*LeadDiscoveryJob, bool) {
	s.jobsMu.RLock()
	defer s.jobsMu.RUnlock()
	job, ok := s.jobs[id]
	return job, ok
}

func (s *EmailMarketingService) ClearLeadPool(ctx context.Context) error {
	if err := s.db.WithContext(ctx).Where("1 = 1").Delete(&models.MarketingEmailEvent{}).Error; err != nil {
		return err
	}
	return s.db.WithContext(ctx).Where("1 = 1").Delete(&models.MarketingLead{}).Error
}

func (s *EmailMarketingService) discoverLeads(ctx context.Context, seedURLs []string, tags string, limit int, report func(LeadDiscoveryProgress)) ([]models.MarketingLead, string, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}

	emailRe := regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	found := map[string]LeadInput{}
	client := &http.Client{Timeout: 20 * time.Second}
	visited := map[string]bool{}
	pagesFetched := 0
	workerCount := marketingLeadWorkerCount()
	reportProgress := func(currentURL string, currentDepth int, queued int) {
		if report == nil {
			return
		}
		report(LeadDiscoveryProgress{
			Status:       "running",
			Progress:     marketingLeadProgress(pagesFetched, len(found), limit),
			PagesScanned: pagesFetched,
			PagesQueued:  queued,
			FoundCount:   len(found),
			Limit:        limit,
			MaxPages:     marketingLeadMaxPages,
			WorkerCount:  workerCount,
			CurrentURL:   currentURL,
			CurrentDepth: currentDepth,
		})
	}

	for _, raw := range seedURLs {
		if len(found) >= limit || pagesFetched >= marketingLeadMaxPages {
			break
		}
		parsed, err := url.Parse(strings.TrimSpace(raw))
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			continue
		}
		parsed.Fragment = ""
		seedKey := canonicalMarketingURL(parsed)
		if seedKey == "" || visited[seedKey] {
			continue
		}
		visited[seedKey] = true

		currentLevel := []marketingCrawlTarget{{u: parsed, depth: 0}}
		for depth := 0; depth <= marketingLeadCrawlDepth && len(currentLevel) > 0 && len(found) < limit && pagesFetched < marketingLeadMaxPages; depth++ {
			sortCrawlTargets(parsed, currentLevel)
			nextLevel := make([]marketingCrawlTarget, 0)
			for len(currentLevel) > 0 && len(found) < limit && pagesFetched < marketingLeadMaxPages {
				batchSize := minInt(len(currentLevel), workerCount, marketingLeadMaxPages-pagesFetched)
				batch := currentLevel[:batchSize]
				currentLevel = currentLevel[batchSize:]
				results := fetchMarketingPagesConcurrently(ctx, client, batch, workerCount)
				for _, result := range results {
					if result.err != nil {
						continue
					}
					pagesFetched++
					reportProgress(result.target.u.String(), result.target.depth, len(currentLevel)+len(results)+len(nextLevel))

					for _, email := range emailRe.FindAllString(result.body, -1) {
						normalized, ok := normalizeMarketingEmail(email)
						if !ok {
							continue
						}
						if emailMatchesURLDomain(normalized, result.target.u) {
							continue
						}
						found[normalized] = LeadInput{
							Email:         normalized,
							Source:        "web_research",
							SourceURL:     result.target.u.String(),
							Tags:          tags,
							ConsentStatus: "unknown",
						}
						reportProgress(result.target.u.String(), result.target.depth, len(currentLevel)+len(results)+len(nextLevel))
						if len(found) >= limit {
							break
						}
					}

					if result.target.depth >= marketingLeadCrawlDepth || len(found) >= limit {
						continue
					}
					for _, link := range extractMarketingLinks(result.target.u, result.body) {
						linkKey := canonicalMarketingURL(link)
						if linkKey == "" || visited[linkKey] {
							continue
						}
						visited[linkKey] = true
						nextLevel = append(nextLevel, marketingCrawlTarget{u: link, depth: result.target.depth + 1})
					}
					if len(found) >= limit || pagesFetched >= marketingLeadMaxPages {
						break
					}
				}
			}
			currentLevel = nextLevel
		}
	}

	inputs := make([]LeadInput, 0, len(found))
	for _, lead := range found {
		inputs = append(inputs, lead)
	}
	sort.Slice(inputs, func(i, j int) bool { return inputs[i].Email < inputs[j].Email })
	leads, err := s.UpsertLeads(ctx, inputs)
	if err != nil {
		return nil, "", err
	}
	csvPath, err := exportMarketingLeadsCSV(leads)
	if err != nil {
		return leads, "", err
	}
	if report != nil {
		report(LeadDiscoveryProgress{
			Status:       "running",
			Progress:     98,
			PagesScanned: pagesFetched,
			FoundCount:   len(leads),
			Limit:        limit,
			MaxPages:     marketingLeadMaxPages,
			WorkerCount:  workerCount,
			CurrentDepth: marketingLeadCrawlDepth,
			CSVPath:      csvPath,
			CSVURL:       marketingCSVURL(csvPath),
		})
	}
	return leads, csvPath, nil
}

func (s *EmailMarketingService) UpsertLeads(ctx context.Context, inputs []LeadInput) ([]models.MarketingLead, error) {
	leads := make([]models.MarketingLead, 0, len(inputs))
	for _, input := range inputs {
		email, ok := normalizeMarketingEmail(input.Email)
		if !ok {
			continue
		}
		if s.mailService != nil {
			if err := s.mailService.ValidateEmail(email); err != nil {
				continue
			}
		}
		if !isLikelyDeliverableMarketingEmail(email) {
			continue
		}
		if sourceURL := strings.TrimSpace(input.SourceURL); sourceURL != "" {
			if parsed, err := url.Parse(sourceURL); err == nil && emailMatchesURLDomain(email, parsed) {
				continue
			}
		}
		consent := normalizeConsent(input.ConsentStatus)
		lead := models.MarketingLead{
			Email:         email,
			Name:          strings.TrimSpace(input.Name),
			Company:       strings.TrimSpace(input.Company),
			Source:        defaultString(input.Source, "manual_import"),
			SourceURL:     strings.TrimSpace(input.SourceURL),
			Tags:          strings.TrimSpace(input.Tags),
			ConsentStatus: consent,
			QualityScore:  scoreLead(input),
		}
		if err := s.db.WithContext(ctx).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "email"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "company", "source", "source_url", "tags", "consent_status", "quality_score", "updated_at"}),
		}).Create(&lead).Error; err != nil {
			return nil, err
		}
		leads = append(leads, lead)
	}
	return leads, nil
}

func (s *EmailMarketingService) ListLeads(ctx context.Context, status, query string, page, pageSize int) ([]models.MarketingLead, int64, error) {
	var leads []models.MarketingLead
	var total int64
	dbq := s.db.WithContext(ctx).Model(&models.MarketingLead{})
	if status != "" {
		dbq = dbq.Where("consent_status = ?", status)
	}
	if query != "" {
		like := "%" + strings.ToLower(query) + "%"
		dbq = dbq.Where("lower(email) LIKE ? OR lower(name) LIKE ? OR lower(company) LIKE ?", like, like, like)
	}
	if err := dbq.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	err := dbq.Order("updated_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&leads).Error
	return leads, total, err
}

func (s *EmailMarketingService) UpdateConsent(ctx context.Context, email, status string) error {
	status = normalizeConsent(status)
	return s.db.WithContext(ctx).Model(&models.MarketingLead{}).
		Where("email = ?", strings.ToLower(strings.TrimSpace(email))).
		Updates(map[string]interface{}{"consent_status": status, "updated_at": time.Now()}).Error
}

func (s *EmailMarketingService) CreateCampaign(ctx context.Context, input CampaignInput) (*models.MarketingCampaign, error) {
	campaign := &models.MarketingCampaign{
		Name:        strings.TrimSpace(input.Name),
		Subject:     strings.TrimSpace(input.Subject),
		PreviewText: strings.TrimSpace(input.PreviewText),
		BodyText:    strings.TrimSpace(input.BodyText),
		BodyHTML:    strings.TrimSpace(input.BodyHTML),
		TargetTags:  strings.TrimSpace(input.TargetTags),
		Status:      "draft",
	}
	if campaign.Name == "" || campaign.Subject == "" || (campaign.BodyText == "" && campaign.BodyHTML == "") {
		return nil, fmt.Errorf("name, subject and body are required")
	}
	return campaign, s.db.WithContext(ctx).Create(campaign).Error
}

func (s *EmailMarketingService) ListCampaigns(ctx context.Context) ([]models.MarketingCampaign, error) {
	var campaigns []models.MarketingCampaign
	err := s.db.WithContext(ctx).Order("created_at DESC").Find(&campaigns).Error
	return campaigns, err
}

func (s *EmailMarketingService) SendCampaign(ctx context.Context, campaignID uint, baseURL string, limit int) (*SendResult, error) {
	var campaign models.MarketingCampaign
	if err := s.db.WithContext(ctx).First(&campaign, campaignID).Error; err != nil {
		return nil, err
	}
	var leads []models.MarketingLead
	query := s.db.WithContext(ctx).Where("consent_status = ?", "opted_in")
	if campaign.TargetTags != "" {
		for _, tag := range splitCSV(campaign.TargetTags) {
			query = query.Where("tags LIKE ?", "%"+tag+"%")
		}
	}
	if limit <= 0 || limit > 500 {
		limit = 500
	}
	if err := query.Order("updated_at DESC").Limit(limit).Find(&leads).Error; err != nil {
		return nil, err
	}

	result := &SendResult{Total: len(leads)}
	_ = s.db.WithContext(ctx).Model(&campaign).Update("status", "sending").Error
	for _, lead := range leads {
		token := randomToken()
		bodyText, bodyHTML := s.renderCampaignBodies(campaign, lead, baseURL, token)
		var err error
		if s.mailService == nil {
			err = fmt.Errorf("mail service is not configured")
		} else {
			err = s.mailService.SendMail(&mail.Mail{
				To:       []string{lead.Email},
				Subject:  campaign.Subject,
				Body:     bodyText,
				HTMLBody: bodyHTML,
				Headers: map[string]string{
					"List-Unsubscribe": fmt.Sprintf("<%s/api/marketing/unsubscribe/%s>", strings.TrimRight(baseURL, "/"), token),
				},
			})
		}
		event := models.MarketingEmailEvent{
			CampaignID: campaign.ID,
			LeadID:     lead.ID,
			Email:      lead.Email,
			Token:      token,
			OccurredAt: timePtr(time.Now()),
		}
		if err != nil {
			result.Failed++
			event.EventType = "failed"
			event.Message = err.Error()
		} else {
			result.Sent++
			event.EventType = "sent"
			_ = s.db.WithContext(ctx).Model(&lead).Update("last_contacted_at", time.Now()).Error
		}
		_ = s.db.WithContext(ctx).Create(&event).Error
	}
	_ = s.db.WithContext(ctx).Model(&campaign).Update("status", "sent").Error
	return result, nil
}

func (s *EmailMarketingService) RecordEvent(ctx context.Context, token, eventType, targetURL, message string) error {
	var sent models.MarketingEmailEvent
	if err := s.db.WithContext(ctx).Where("token = ? AND event_type = ?", token, "sent").First(&sent).Error; err != nil {
		return err
	}
	now := time.Now()
	event := models.MarketingEmailEvent{
		CampaignID: sent.CampaignID,
		LeadID:     sent.LeadID,
		Email:      sent.Email,
		EventType:  eventType,
		Token:      token,
		URL:        targetURL,
		Message:    message,
		OccurredAt: &now,
	}
	if eventType == "unsubscribed" {
		_ = s.UpdateConsent(ctx, sent.Email, "unsubscribed")
	}
	return s.db.WithContext(ctx).Create(&event).Error
}

func (s *EmailMarketingService) CampaignStats(ctx context.Context, campaignID uint) (map[string]interface{}, error) {
	var rows []struct {
		EventType string
		Count     int64
	}
	if err := s.db.WithContext(ctx).Model(&models.MarketingEmailEvent{}).
		Select("event_type, count(*) as count").
		Where("campaign_id = ?", campaignID).
		Group("event_type").Scan(&rows).Error; err != nil {
		return nil, err
	}
	stats := map[string]interface{}{"campaign_id": campaignID}
	for _, row := range rows {
		stats[row.EventType] = row.Count
	}
	return stats, nil
}

func (s *EmailMarketingService) renderCampaignBodies(c models.MarketingCampaign, l models.MarketingLead, baseURL, token string) (string, string) {
	unsub := fmt.Sprintf("%s/api/marketing/unsubscribe/%s", strings.TrimRight(baseURL, "/"), token)
	open := fmt.Sprintf("%s/api/marketing/open/%s.gif", strings.TrimRight(baseURL, "/"), token)
	text := replaceVars(c.BodyText, l) + "\n\n退订链接: " + unsub
	html := c.BodyHTML
	if html == "" {
		html = "<p>" + strings.ReplaceAll(replaceVars(c.BodyText, l), "\n", "<br>") + "</p>"
	} else {
		html = replaceVars(html, l)
	}
	html += fmt.Sprintf(`<p style="font-size:12px;color:#64748b">不想再收到此类邮件？<a href="%s">点击退订</a></p><img src="%s" width="1" height="1" alt="">`, unsub, open)
	return text, html
}

func replaceVars(body string, lead models.MarketingLead) string {
	replacer := strings.NewReplacer(
		"{{email}}", lead.Email,
		"{{name}}", defaultString(lead.Name, "朋友"),
		"{{company}}", lead.Company,
	)
	return replacer.Replace(body)
}

func normalizeConsent(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "opted_in", "unsubscribed", "bounced":
		return strings.ToLower(strings.TrimSpace(status))
	default:
		return "unknown"
	}
}

func scoreLead(input LeadInput) int {
	score := 50
	if input.Name != "" {
		score += 10
	}
	if input.Company != "" {
		score += 10
	}
	if input.SourceURL != "" {
		score += 10
	}
	if normalizeConsent(input.ConsentStatus) == "opted_in" {
		score += 20
	}
	if score > 100 {
		return 100
	}
	return score
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func isDisposableAssetAddress(email string) bool {
	blocked := []string{".png@", ".jpg@", ".jpeg@", ".gif@", ".webp@", "example.com", "example.org", "example.net"}
	for _, item := range blocked {
		if strings.Contains(email, item) {
			return true
		}
	}
	return false
}

func normalizeMarketingEmail(raw string) (string, bool) {
	email := strings.ToLower(strings.Trim(raw, " \t\r\n.,;:()[]<>\"'"))
	if email == "" || isDisposableAssetAddress(email) {
		return "", false
	}
	address, err := netmail.ParseAddress(email)
	if err != nil || strings.ToLower(address.Address) != email {
		return "", false
	}
	if !isLikelyDeliverableMarketingEmail(email) {
		return "", false
	}
	return email, true
}

func isLikelyDeliverableMarketingEmail(email string) bool {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}
	local := parts[0]
	domain := parts[1]
	if local == "" || domain == "" || len(local) > 64 || len(email) > 254 {
		return false
	}
	if strings.Contains(domain, "..") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return false
	}
	domainParts := strings.Split(domain, ".")
	if len(domainParts) < 2 {
		return false
	}
	tld := domainParts[len(domainParts)-1]
	if len(tld) < 2 || len(tld) > 24 {
		return false
	}
	for _, label := range domainParts {
		if label == "" || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
	}
	blockedDomains := []string{
		"localhost", "localdomain", "invalid", "test", "email.com", "mailinator.com",
		"tempmail.com", "10minutemail.com", "guerrillamail.com", "yopmail.com",
	}
	for _, blocked := range blockedDomains {
		if domain == blocked || strings.HasSuffix(domain, "."+blocked) {
			return false
		}
	}
	blockedLocals := []string{
		"yourname", "username", "name", "email", "example", "test", "testing",
		"noreply", "no-reply", "donotreply", "do-not-reply", "null", "none",
	}
	for _, blocked := range blockedLocals {
		if local == blocked {
			return false
		}
	}
	if strings.HasPrefix(local, "example") || strings.HasPrefix(local, "test") {
		return false
	}
	return true
}

func emailMatchesURLDomain(email string, pageURL *url.URL) bool {
	if pageURL == nil {
		return false
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}
	emailDomain := strings.ToLower(strings.Trim(parts[1], "."))
	pageHost := strings.ToLower(strings.Trim(pageURL.Hostname(), "."))
	if emailDomain == "" || pageHost == "" {
		return false
	}
	emailRoot := registeredDomain(emailDomain)
	pageRoot := registeredDomain(pageHost)
	return emailRoot != "" && pageRoot != "" && emailRoot == pageRoot
}

func registeredDomain(host string) string {
	host = strings.ToLower(strings.Trim(host, "."))
	if host == "" {
		return ""
	}
	root, err := publicsuffix.EffectiveTLDPlusOne(host)
	if err == nil {
		return root
	}
	return host
}

func exportMarketingLeadsCSV(leads []models.MarketingLead) (string, error) {
	if err := os.MkdirAll(marketingLeadCSVDir, 0755); err != nil {
		return "", err
	}
	filename := fmt.Sprintf("email-leads-%s.csv", time.Now().Format("20060102-150405"))
	path := filepath.Join(marketingLeadCSVDir, filename)
	if err := writeMarketingLeadsCSV(path, leads); err != nil {
		return "", err
	}
	if err := writeMarketingLeadsCSV(marketingLeadCSVLatest, leads); err != nil {
		return "", err
	}
	return filepath.ToSlash(path), nil
}

func writeMarketingLeadsCSV(path string, leads []models.MarketingLead) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{"email", "name", "company", "source", "source_url", "tags", "consent_status", "quality_score", "updated_at"}); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, lead := range leads {
		email, ok := normalizeMarketingEmail(lead.Email)
		if !ok || seen[email] {
			continue
		}
		seen[email] = true
		if err := writer.Write([]string{
			email,
			lead.Name,
			lead.Company,
			lead.Source,
			lead.SourceURL,
			lead.Tags,
			lead.ConsentStatus,
			fmt.Sprintf("%d", lead.QualityScore),
			lead.UpdatedAt.Format(time.RFC3339),
		}); err != nil {
			return err
		}
	}
	return writer.Error()
}

func marketingCSVURL(path string) string {
	if path == "" {
		return ""
	}
	return "/api/marketing/download/" + filepath.Base(path)
}

func fetchMarketingPage(ctx context.Context, client *http.Client, pageURL *url.URL) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "AideCMS-MarketingLeadResearch/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.8,*/*;q=0.1")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("page returned %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, marketingLeadPageBytes))
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func fetchMarketingPagesConcurrently(ctx context.Context, client *http.Client, targets []marketingCrawlTarget, workerCount int) []marketingCrawlResult {
	if len(targets) == 0 {
		return nil
	}
	if workerCount < 1 {
		workerCount = 1
	}
	workerCount = minInt(workerCount, len(targets))
	jobs := make(chan marketingCrawlTarget)
	results := make(chan marketingCrawlResult, len(targets))
	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for target := range jobs {
				body, err := fetchMarketingPage(ctx, client, target.u)
				results <- marketingCrawlResult{target: target, body: body, err: err}
			}
		}()
	}
	for _, target := range targets {
		jobs <- target
	}
	close(jobs)
	wg.Wait()
	close(results)

	out := make([]marketingCrawlResult, 0, len(targets))
	for result := range results {
		out = append(out, result)
	}
	return out
}

func extractMarketingLinks(base *url.URL, body string) []*url.URL {
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return nil
	}
	links := make([]*url.URL, 0)
	seen := map[string]bool{}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "a" {
			for _, attr := range node.Attr {
				if strings.EqualFold(attr.Key, "href") {
					if link := normalizeMarketingLink(base, attr.Val); link != nil {
						key := canonicalMarketingURL(link)
						if key != "" && !seen[key] {
							seen[key] = true
							links = append(links, link)
						}
					}
					break
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	sort.SliceStable(links, func(i, j int) bool {
		return marketingLinkPriority(base, links[i]) < marketingLinkPriority(base, links[j])
	})
	return links
}

func sortCrawlTargets(base *url.URL, targets []marketingCrawlTarget) {
	sort.SliceStable(targets, func(i, j int) bool {
		leftPriority := marketingLinkPriority(base, targets[i].u)
		rightPriority := marketingLinkPriority(base, targets[j].u)
		if leftPriority != rightPriority {
			return leftPriority < rightPriority
		}
		return canonicalMarketingURL(targets[i].u) < canonicalMarketingURL(targets[j].u)
	})
}

func normalizeMarketingLink(base *url.URL, raw string) *url.URL {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "tel:") ||
		strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "data:") {
		return nil
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	resolved := base.ResolveReference(parsed)
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return nil
	}
	if registeredDomain(resolved.Hostname()) != registeredDomain(base.Hostname()) {
		return nil
	}
	if isMarketingAssetPath(resolved.Path) {
		return nil
	}
	resolved.Fragment = ""
	return resolved
}

func marketingLinkPriority(base *url.URL, link *url.URL) int {
	if link == nil {
		return 100
	}
	path := strings.ToLower(link.Path)
	if strings.HasPrefix(path, "/info/adfree/") || strings.HasPrefix(path, "/info/adcommercial/") {
		return 0
	}
	if strings.HasPrefix(path, "/info/") && strings.HasSuffix(path, ".html") {
		return 1
	}
	if base != nil && strings.HasPrefix(path, strings.ToLower(pathDir(base.Path))) {
		return 2
	}
	if strings.Contains(path, "contact") || strings.Contains(path, "about") {
		return 3
	}
	if strings.Contains(path, "login") || strings.Contains(path, "signup") || strings.Contains(path, "register") {
		return 20
	}
	return 10
}

func pathDir(path string) string {
	if path == "" || path == "/" {
		return "/"
	}
	idx := strings.LastIndex(path, "/")
	if idx < 0 {
		return "/"
	}
	return path[:idx+1]
}

func canonicalMarketingURL(pageURL *url.URL) string {
	if pageURL == nil || pageURL.Scheme == "" || pageURL.Host == "" {
		return ""
	}
	copyURL := *pageURL
	copyURL.Scheme = strings.ToLower(copyURL.Scheme)
	copyURL.Host = strings.ToLower(copyURL.Host)
	copyURL.Fragment = ""
	return copyURL.String()
}

func isMarketingAssetPath(path string) bool {
	lower := strings.ToLower(path)
	assetSuffixes := []string{
		".7z", ".avi", ".css", ".csv", ".doc", ".docx", ".gif", ".gz", ".ico", ".jpeg", ".jpg",
		".js", ".json", ".mov", ".mp3", ".mp4", ".pdf", ".png", ".ppt", ".pptx", ".rar", ".svg",
		".tar", ".webm", ".webp", ".xls", ".xlsx", ".xml", ".zip",
	}
	for _, suffix := range assetSuffixes {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

func marketingLeadWorkerCount() int {
	workers := runtime.NumCPU() * 2
	if workers < 2 {
		return 2
	}
	if workers > 12 {
		return 12
	}
	return workers
}

func marketingLeadProgress(pagesScanned, foundCount, limit int) int {
	pageProgress := pagesScanned * 100 / marketingLeadMaxPages
	foundProgress := 0
	if limit > 0 {
		foundProgress = foundCount * 100 / limit
	}
	progress := pageProgress
	if foundProgress > progress {
		progress = foundProgress
	}
	if progress < 1 {
		return 1
	}
	if progress > 95 {
		return 95
	}
	return progress
}

func minInt(values ...int) int {
	if len(values) == 0 {
		return 0
	}
	min := values[0]
	for _, value := range values[1:] {
		if value < min {
			min = value
		}
	}
	return min
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func randomToken() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func timePtr(t time.Time) *time.Time {
	return &t
}

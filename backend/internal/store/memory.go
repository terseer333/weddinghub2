package store

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"weddinghub/backend/internal/domain"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrUnauthorized  = errors.New("unauthorized")
)

type Store struct {
	mu          sync.RWMutex
	nextID      int
	accounts    map[string]domain.Account
	emailToUser map[string]string
	tokens      map[string]string
	wedding     domain.Wedding
	guests      map[string]domain.Guest
	rsvps       map[string]domain.RSVPSubmission
	photos      map[string]domain.GalleryPhoto
	templates   map[string]domain.InvitationTemplate
	tasks       []domain.PlanningTask
}

func NewSeeded() *Store {
	weddingDate := time.Date(2026, 9, 12, 17, 30, 0, 0, time.UTC)
	s := &Store{
		nextID:      1000,
		accounts:    make(map[string]domain.Account),
		emailToUser: make(map[string]string),
		tokens:      make(map[string]string),
		guests:      make(map[string]domain.Guest),
		rsvps:       make(map[string]domain.RSVPSubmission),
		photos:      make(map[string]domain.GalleryPhoto),
		templates:   make(map[string]domain.InvitationTemplate),
		wedding: domain.Wedding{
			ID:              "wed_001",
			CoupleNames:     "Sarah & James",
			PartnerOne:      "Sarah Jenkins",
			PartnerTwo:      "James Montgomery",
			Email:           "sarahandjames@forever.com",
			Date:            weddingDate,
			Venue:           "The Glass Conservatory",
			GuestCap:        200,
			Subscription:    "Heirloom",
			WebsiteTemplate: "timeless-elegance",
		},
		tasks: []domain.PlanningTask{
			{ID: "task_001", Title: "Finalize guest list", Category: "Guests", Completed: true},
			{ID: "task_002", Title: "Send RSVP reminders", Category: "RSVP", Completed: false},
			{ID: "task_003", Title: "Approve invitation suite", Category: "Stationery", Completed: false},
			{ID: "task_004", Title: "Curate wedding gallery", Category: "Gallery", Completed: false},
		},
	}

	_, _ = s.Register("Sarah & James", "sarahandjames@forever.com", "weddinghub-demo", domain.RoleBride)

	for _, guest := range []domain.Guest{
		{ID: "guest_001", Name: "Eleanor Mitchell", Email: "eleanor.m@example.com", Group: "Family", Status: domain.RSVPAttending, MealChoice: "Salmon Fillet", PartySize: 2},
		{ID: "guest_002", Name: "Julian de Silva", Email: "j.desilva@tech.co", Group: "Friends", Status: domain.RSVPPending, MealChoice: "", PartySize: 1},
		{ID: "guest_003", Name: "Marcus Knight", Email: "m.knight@agency.org", Group: "Colleagues", Status: domain.RSVPDeclined, MealChoice: "", PartySize: 1},
		{ID: "guest_004", Name: "Sarah Chen", Email: "s.chen@design.io", Group: "Friends", Status: domain.RSVPAttending, MealChoice: "Wild Mushroom Risotto", PartySize: 1},
	} {
		guest.UpdatedAt = time.Now().UTC()
		s.guests[guest.ID] = guest
	}

	for _, photo := range []domain.GalleryPhoto{
		{ID: "photo_001", Album: "Engagement", Title: "Garden portraits", URL: "https://images.unsplash.com/photo-1519741497674-611481863552", Featured: true},
		{ID: "photo_002", Album: "Wedding Day", Title: "Reception details", URL: "https://images.unsplash.com/photo-1464366400600-7168b8af9bc3", Featured: true},
		{ID: "photo_003", Album: "Bridal Shower", Title: "Champagne toast", URL: "https://images.unsplash.com/photo-1523438885200-e635ba2c371e", Featured: false},
	} {
		photo.CreatedAt = time.Now().UTC()
		s.photos[photo.ID] = photo
	}

	for _, template := range []domain.InvitationTemplate{
		{ID: "timeless-elegance", Name: "Timeless Elegance", Style: "Classic editorial", Description: "A refined serif-forward suite for formal celebrations."},
		{ID: "bloom", Name: "Bloom", Style: "Romantic botanical", Description: "Soft florals, blush accents, and graceful RSVP cards."},
		{ID: "marble-gold", Name: "Marble & Gold", Style: "Modern luxury", Description: "Champagne foil details with a clean gallery layout."},
	} {
		s.templates[template.ID] = template
	}

	return s
}

func (s *Store) Register(fullName, email, password string, role domain.Role) (domain.User, string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	email = strings.ToLower(strings.TrimSpace(email))
	if existing := s.emailToUser[email]; existing != "" {
		return domain.User{}, ""
	}

	id := s.newIDLocked("user")
	user := domain.User{
		ID:        id,
		FullName:  strings.TrimSpace(fullName),
		Email:     email,
		Role:      role,
		CreatedAt: time.Now().UTC(),
	}
	s.accounts[id] = domain.Account{User: user, PasswordHash: hashPassword(password)}
	s.emailToUser[email] = id
	token := s.issueTokenLocked(id)
	return user, token
}

func (s *Store) Login(email, password string) (domain.User, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := s.emailToUser[strings.ToLower(strings.TrimSpace(email))]
	account, ok := s.accounts[id]
	if !ok || account.PasswordHash != hashPassword(password) {
		return domain.User{}, "", ErrUnauthorized
	}
	return account.User, s.issueTokenLocked(id), nil
}

func (s *Store) UserByToken(token string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id := s.tokens[token]
	account, ok := s.accounts[id]
	if !ok {
		return domain.User{}, ErrUnauthorized
	}
	return account.User, nil
}

func (s *Store) Wedding() domain.Wedding {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.wedding
}

func (s *Store) UpdateWedding(w domain.Wedding) domain.Wedding {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.ID = s.wedding.ID
	s.wedding = w
	return s.wedding
}

func (s *Store) Guests() []domain.Guest {
	s.mu.RLock()
	defer s.mu.RUnlock()
	guests := make([]domain.Guest, 0, len(s.guests))
	for _, guest := range s.guests {
		guests = append(guests, guest)
	}
	sort.Slice(guests, func(i, j int) bool {
		return guests[i].Name < guests[j].Name
	})
	return guests
}

func (s *Store) CreateGuest(guest domain.Guest) domain.Guest {
	s.mu.Lock()
	defer s.mu.Unlock()
	guest.ID = s.newIDLocked("guest")
	guest.UpdatedAt = time.Now().UTC()
	if guest.Status == "" {
		guest.Status = domain.RSVPPending
	}
	if guest.PartySize == 0 {
		guest.PartySize = 1
	}
	s.guests[guest.ID] = guest
	return guest
}

func (s *Store) UpdateGuest(id string, guest domain.Guest) (domain.Guest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.guests[id]; !ok {
		return domain.Guest{}, ErrNotFound
	}
	guest.ID = id
	guest.UpdatedAt = time.Now().UTC()
	s.guests[id] = guest
	return guest, nil
}

func (s *Store) DeleteGuest(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.guests[id]; !ok {
		return ErrNotFound
	}
	delete(s.guests, id)
	return nil
}

func (s *Store) SubmitRSVP(input domain.RSVPSubmission) domain.RSVPSubmission {
	s.mu.Lock()
	defer s.mu.Unlock()

	input.ID = s.newIDLocked("rsvp")
	input.SubmittedAt = time.Now().UTC()
	if input.PartySize == 0 {
		input.PartySize = 1
	}
	input.Status = normalizeRSVP(input.Status)

	guestID := input.GuestID
	if guestID == "" {
		for id, guest := range s.guests {
			if strings.EqualFold(guest.Email, input.Email) {
				guestID = id
				break
			}
		}
	}
	if guestID == "" {
		guestID = s.newIDLocked("guest")
	}
	input.GuestID = guestID

	guest := domain.Guest{
		ID:              guestID,
		Name:            input.Name,
		Email:           strings.ToLower(input.Email),
		Group:           "RSVP",
		Status:          input.Status,
		MealChoice:      input.MealChoice,
		PartySize:       input.PartySize,
		DietaryRequests: input.DietaryRequests,
		UpdatedAt:       input.SubmittedAt,
	}
	if existing, ok := s.guests[guestID]; ok {
		guest.Group = existing.Group
	}
	s.guests[guestID] = guest
	s.rsvps[input.ID] = input
	return input
}

func (s *Store) Dashboard() domain.DashboardSummary {
	wedding := s.Wedding()
	templates := s.Templates()
	template := domain.InvitationTemplate{}
	for _, item := range templates {
		if item.ID == wedding.WebsiteTemplate {
			template = item
			break
		}
	}
	guests := s.Guests()
	if len(guests) > 4 {
		guests = guests[:4]
	}
	return domain.DashboardSummary{
		Wedding:        wedding,
		GuestStats:     s.GuestStats(),
		RecentGuests:   guests,
		Tasks:          append([]domain.PlanningTask(nil), s.tasks...),
		ActiveTemplate: template,
	}
}

func (s *Store) GuestStats() domain.GuestStats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	stats := domain.GuestStats{Total: len(s.guests), GuestCap: s.wedding.GuestCap}
	for _, guest := range s.guests {
		switch guest.Status {
		case domain.RSVPAttending:
			stats.Attending += guest.PartySize
		case domain.RSVPDeclined:
			stats.Declined += guest.PartySize
		default:
			stats.Pending += guest.PartySize
		}
	}
	return stats
}

func (s *Store) Analytics() domain.Analytics {
	guests := s.Guests()
	stats := s.GuestStats()
	mealBreakdown := map[string]int{}
	groupBreakdown := map[string]int{}
	for _, guest := range guests {
		groupBreakdown[guest.Group]++
		if guest.MealChoice != "" {
			mealBreakdown[guest.MealChoice] += guest.PartySize
		}
	}
	totalResponses := stats.Attending + stats.Declined
	responseRate := 0.0
	if stats.Total > 0 {
		responseRate = float64(totalResponses) / float64(stats.Total)
	}
	return domain.Analytics{
		GuestStats:      stats,
		MealBreakdown:   mealBreakdown,
		GroupBreakdown:  groupBreakdown,
		ResponseRate:    responseRate,
		RecentResponses: s.RecentRSVPs(),
	}
}

func (s *Store) RecentRSVPs() []domain.RSVPSubmission {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rsvps := make([]domain.RSVPSubmission, 0, len(s.rsvps))
	for _, rsvp := range s.rsvps {
		rsvps = append(rsvps, rsvp)
	}
	sort.Slice(rsvps, func(i, j int) bool {
		return rsvps[i].SubmittedAt.After(rsvps[j].SubmittedAt)
	})
	if len(rsvps) > 10 {
		return rsvps[:10]
	}
	return rsvps
}

func (s *Store) Photos() []domain.GalleryPhoto {
	s.mu.RLock()
	defer s.mu.RUnlock()
	photos := make([]domain.GalleryPhoto, 0, len(s.photos))
	for _, photo := range s.photos {
		photos = append(photos, photo)
	}
	sort.Slice(photos, func(i, j int) bool {
		return photos[i].CreatedAt.After(photos[j].CreatedAt)
	})
	return photos
}

func (s *Store) CreatePhoto(photo domain.GalleryPhoto) domain.GalleryPhoto {
	s.mu.Lock()
	defer s.mu.Unlock()
	photo.ID = s.newIDLocked("photo")
	photo.CreatedAt = time.Now().UTC()
	s.photos[photo.ID] = photo
	return photo
}

func (s *Store) Templates() []domain.InvitationTemplate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	templates := make([]domain.InvitationTemplate, 0, len(s.templates))
	for _, template := range s.templates {
		templates = append(templates, template)
	}
	sort.Slice(templates, func(i, j int) bool {
		return templates[i].Name < templates[j].Name
	})
	return templates
}

func (s *Store) newIDLocked(prefix string) string {
	s.nextID++
	return fmt.Sprintf("%s_%d", prefix, s.nextID)
}

func (s *Store) issueTokenLocked(userID string) string {
	token := fmt.Sprintf("demo_%s_%d", userID, time.Now().UnixNano())
	s.tokens[token] = userID
	return token
}

func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

func normalizeRSVP(status domain.RSVPStatus) domain.RSVPStatus {
	switch status {
	case domain.RSVPAttending, "accepts with pleasure":
		return domain.RSVPAttending
	case domain.RSVPDeclined, "declines with regret":
		return domain.RSVPDeclined
	default:
		return domain.RSVPPending
	}
}

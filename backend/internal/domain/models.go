package domain

import "time"

type Role string

const (
	RoleBride   Role = "bride"
	RoleGroom   Role = "groom"
	RolePlanner Role = "planner"
	RoleGuest   Role = "guest"
)

type RSVPStatus string

const (
	RSVPAttending RSVPStatus = "attending"
	RSVPPending   RSVPStatus = "pending"
	RSVPDeclined  RSVPStatus = "declined"
)

type User struct {
	ID        string    `json:"id"`
	FullName  string    `json:"full_name"`
	Email     string    `json:"email"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type Account struct {
	User         User
	PasswordHash string
}

type Wedding struct {
	ID              string    `json:"id"`
	CoupleNames     string    `json:"couple_names"`
	PartnerOne      string    `json:"partner_one"`
	PartnerTwo      string    `json:"partner_two"`
	Email           string    `json:"email"`
	Date            time.Time `json:"date"`
	Venue           string    `json:"venue"`
	GuestCap        int       `json:"guest_cap"`
	Subscription    string    `json:"subscription"`
	WebsiteTemplate string    `json:"website_template"`
}

type Guest struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Group           string     `json:"group"`
	Status          RSVPStatus `json:"status"`
	MealChoice      string     `json:"meal_choice"`
	PartySize       int        `json:"party_size"`
	DietaryRequests string     `json:"dietary_requests,omitempty"`
	Notes           string     `json:"notes,omitempty"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type RSVPSubmission struct {
	ID              string     `json:"id"`
	GuestID         string     `json:"guest_id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Status          RSVPStatus `json:"status"`
	PartySize       int        `json:"party_size"`
	MealChoice      string     `json:"meal_choice"`
	DietaryRequests string     `json:"dietary_requests"`
	SubmittedAt     time.Time  `json:"submitted_at"`
}

type GalleryPhoto struct {
	ID        string    `json:"id"`
	Album     string    `json:"album"`
	Title     string    `json:"title"`
	URL       string    `json:"url"`
	Featured  bool      `json:"featured"`
	CreatedAt time.Time `json:"created_at"`
}

type InvitationTemplate struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Style       string `json:"style"`
	Description string `json:"description"`
}

type DashboardSummary struct {
	Wedding        Wedding            `json:"wedding"`
	GuestStats     GuestStats         `json:"guest_stats"`
	RecentGuests   []Guest            `json:"recent_guests"`
	Tasks          []PlanningTask     `json:"tasks"`
	ActiveTemplate InvitationTemplate `json:"active_template"`
}

type GuestStats struct {
	Total     int `json:"total"`
	Attending int `json:"attending"`
	Pending   int `json:"pending"`
	Declined  int `json:"declined"`
	GuestCap  int `json:"guest_cap"`
}

type PlanningTask struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Category  string `json:"category"`
	Completed bool   `json:"completed"`
}

type Analytics struct {
	GuestStats      GuestStats       `json:"guest_stats"`
	MealBreakdown   map[string]int   `json:"meal_breakdown"`
	GroupBreakdown  map[string]int   `json:"group_breakdown"`
	ResponseRate    float64          `json:"response_rate"`
	RecentResponses []RSVPSubmission `json:"recent_responses"`
}

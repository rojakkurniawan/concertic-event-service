package response

import (
	"time"

	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
)

// TicketResponse represents the standard success envelope for ticket data.
type TicketResponse struct {
	Data Ticket `json:"data"`
} // @name v1.TicketResponse

// TicketListResponse represents the paginated success envelope for ticket collections.
type TicketListResponse struct {
	Data []Ticket `json:"data"`
	Meta PageMeta `json:"meta"`
} // @name v1.TicketListResponse

// Ticket contains the ticket fields returned by the API.
type Ticket struct {
	ID                string     `json:"id"                  examples:"7c9e6679-7425-40de-944b-e07fc1f90ae2"`
	EventID           string     `json:"event_id"            examples:"550e8400-e29b-41d4-a716-446655440000"`
	Category          *string    `json:"category,omitempty"  examples:"Regular"`
	Name              string     `json:"name"                examples:"Festival"`
	Price             string     `json:"price"               examples:"250000.00"`
	Stock             int        `json:"stock"               examples:"500"`
	Status            string     `json:"status"              examples:"on_sale"`
	IsBundle          bool       `json:"is_bundle"           examples:"false"`
	BundleAmount      int        `json:"bundle_amount"       examples:"1"`
	MaxPerTransaction int        `json:"max_per_transaction" examples:"4"`
	ValidOn           time.Time  `json:"valid_on"            examples:"2026-11-20T00:00:00Z"`
	SaleStartsAt      *time.Time `json:"sale_starts_at,omitempty" examples:"2026-06-01T00:00:00Z"`
	SaleEndsAt        *time.Time `json:"sale_ends_at,omitempty" examples:"2026-07-01T11:00:00Z"`
	CreatedAt         time.Time  `json:"created_at"          examples:"2026-04-20T08:00:00Z"`
	UpdatedAt         time.Time  `json:"updated_at"          examples:"2026-06-01T00:00:00Z"`
} // @name v1.Ticket

func newTicket(ticket entity.Ticket) Ticket {
	item := Ticket{
		ID:                ticket.ID,
		EventID:           ticket.EventID,
		Category:          ticket.Category,
		Name:              ticket.Name,
		Price:             ticket.Price.StringFixed(2),
		Stock:             ticket.Stock,
		Status:            string(ticket.Status),
		IsBundle:          ticket.IsBundle,
		BundleAmount:      ticket.BundleAmount,
		MaxPerTransaction: ticket.MaxPerTransaction,
		ValidOn:           ticket.ValidOn.UTC(),
		CreatedAt:         ticket.CreatedAt.UTC(),
		UpdatedAt:         ticket.UpdatedAt.UTC(),
	}

	if ticket.SaleStartsAt != nil {
		saleStartsAt := ticket.SaleStartsAt.UTC()
		item.SaleStartsAt = &saleStartsAt
	}

	if ticket.SaleEndsAt != nil {
		saleEndsAt := ticket.SaleEndsAt.UTC()
		item.SaleEndsAt = &saleEndsAt
	}

	return item
}

// NewTicketResponse converts a ticket entity into an API response using UTC timestamps.
func NewTicketResponse(ticket entity.Ticket) TicketResponse {
	return TicketResponse{Data: newTicket(ticket)}
}

// NewTicketListResponse converts a paginated ticket list into an API response.
func NewTicketListResponse(list entity.TicketList) TicketListResponse {
	tickets := make([]Ticket, 0, len(list.Items))

	for _, ticket := range list.Items {
		tickets = append(tickets, newTicket(ticket))
	}

	return TicketListResponse{
		Data: tickets,
		Meta: PageMeta{
			Page:  list.Page,
			Limit: list.Limit,
			Total: list.Total,
		},
	}
}

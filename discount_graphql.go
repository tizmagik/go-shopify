package goshopify

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
)

// DiscountGraphQLService is an interface for managing discounts using the GraphQL Admin API.
// This is the modern replacement for the deprecated PriceRuleService and DiscountCodeService.
// See: https://shopify.dev/docs/api/admin-graphql/latest/mutations
type DiscountGraphQLService interface {
	// Code discount operations
	CodeBasicCreate(ctx context.Context, input DiscountCodeBasicInput) (*CodeDiscountNode, error)
	CodeBasicUpdate(ctx context.Context, id string, input DiscountCodeBasicInput) (*CodeDiscountNode, error)
	CodeBxgyCreate(ctx context.Context, input DiscountCodeBxgyInput) (*CodeDiscountNode, error)

	// Automatic discount operations
	AutomaticBasicCreate(ctx context.Context, input DiscountAutomaticBasicInput) (*AutomaticDiscountNode, error)
	AutomaticBasicUpdate(ctx context.Context, id string, input DiscountAutomaticBasicInput) (*AutomaticDiscountNode, error)

	// Query operations
	CodeDiscountNodesList(ctx context.Context, opts CodeDiscountNodesListOptions) ([]CodeDiscountNode, *GraphQLPagination, error)
	CodeDiscountNodesGet(ctx context.Context, id string) (*CodeDiscountNode, error)

	// Delete operations
	DiscountDelete(ctx context.Context, id string) error
}

// DiscountGraphQLServiceOp handles communication with the GraphQL discount methods.
type DiscountGraphQLServiceOp struct {
	client *Client
}

// DiscountStatus represents the status of a discount
type DiscountStatus string

const (
	DiscountStatusActive   DiscountStatus = "ACTIVE"
	DiscountStatusExpired  DiscountStatus = "EXPIRED"
	DiscountStatusScheduled DiscountStatus = "SCHEDULED"
)

// DiscountGraphQLValueType represents the type of discount value in GraphQL
type DiscountGraphQLValueType string

const (
	DiscountGraphQLValueTypePercentage   DiscountGraphQLValueType = "PERCENTAGE"
	DiscountGraphQLValueTypeFixedAmount  DiscountGraphQLValueType = "FIXED_AMOUNT"
)

// DiscountCustomerSelection represents who can use the discount
type DiscountCustomerSelection string

const (
	DiscountCustomerSelectionAll          DiscountCustomerSelection = "ALL"
	DiscountCustomerSelectionPrerequisite DiscountCustomerSelection = "PREREQUISITE"
)

// CodeDiscountNode represents a code discount in GraphQL
type CodeDiscountNode struct {
	ID                     string                  `json:"id"`
	Title                  string                  `json:"title"`
	Status                 DiscountStatus          `json:"status"`
	Summary                string                  `json:"summary"`
	CreatedAt              *time.Time              `json:"createdAt"`
	UpdatedAt              *time.Time              `json:"updatedAt"`
	StartsAt               *time.Time              `json:"startsAt"`
	EndsAt                 *time.Time              `json:"endsAt"`
	AppliesOncePerCustomer bool                    `json:"appliesOncePerCustomer"`
	AsyncUsageCount        int                     `json:"asyncUsageCount"`
	CodesCount             int                     `json:"codesCount"`
	Codes                  []DiscountRedeemCode    `json:"codes"`
	TotalSales             *decimal.Decimal        `json:"totalSales"`
	CustomerGets           *DiscountCustomerGets   `json:"customerGets"`
	CustomerSelection      *DiscountCustomerBuys   `json:"customerSelection"`
	MinimumRequirement     *DiscountMinimumRequirement `json:"minimumRequirement"`
	UsageLimit             *int                    `json:"usageLimit"`
}

// AutomaticDiscountNode represents an automatic discount in GraphQL
type AutomaticDiscountNode struct {
	ID                     string                  `json:"id"`
	Title                  string                  `json:"title"`
	Status                 DiscountStatus          `json:"status"`
	Summary                string                  `json:"summary"`
	CreatedAt              *time.Time              `json:"createdAt"`
	UpdatedAt              *time.Time              `json:"updatedAt"`
	StartsAt               *time.Time              `json:"startsAt"`
	EndsAt                 *time.Time              `json:"endsAt"`
	AppliesOncePerCustomer bool                    `json:"appliesOncePerCustomer"`
	AsyncUsageCount        int                     `json:"asyncUsageCount"`
	TotalSales             *decimal.Decimal        `json:"totalSales"`
	CustomerGets           *DiscountCustomerGets   `json:"customerGets"`
	CustomerSelection      *DiscountCustomerBuys   `json:"customerSelection"`
	MinimumRequirement     *DiscountMinimumRequirement `json:"minimumRequirement"`
}

// DiscountRedeemCode represents a discount code
type DiscountRedeemCode struct {
	Code       string `json:"code"`
	UsageCount int    `json:"usageCount"`
}

// DiscountCodeBasicInput represents input for creating/updating a basic code discount
type DiscountCodeBasicInput struct {
	Title                  string                       `json:"title"`
	Code                   string                       `json:"code,omitempty"`
	StartsAt               *time.Time                   `json:"startsAt,omitempty"`
	EndsAt                 *time.Time                   `json:"endsAt,omitempty"`
	CustomerSelection      *DiscountCustomerBuys        `json:"customerSelection,omitempty"`
	CustomerGets           *DiscountCustomerGets        `json:"customerGets"`
	MinimumRequirement     *DiscountMinimumRequirement  `json:"minimumRequirement,omitempty"`
	UsageLimit             *int                         `json:"usageLimit,omitempty"`
	AppliesOncePerCustomer *bool                        `json:"appliesOncePerCustomer,omitempty"`
	CombinesWith           *DiscountCombinesWith        `json:"combinesWith,omitempty"`
}

// DiscountCodeBxgyInput represents input for "Buy X Get Y" discount
type DiscountCodeBxgyInput struct {
	Title                  string                       `json:"title"`
	Code                   string                       `json:"code,omitempty"`
	StartsAt               *time.Time                   `json:"startsAt,omitempty"`
	EndsAt                 *time.Time                   `json:"endsAt,omitempty"`
	CustomerBuys           *DiscountCustomerBuys        `json:"customerBuys"`
	CustomerGets           *DiscountCustomerGets        `json:"customerGets"`
	CustomerSelection      *DiscountCustomerSelection   `json:"customerSelection,omitempty"`
	UsageLimit             *int                         `json:"usageLimit,omitempty"`
	AppliesOncePerCustomer *bool                        `json:"appliesOncePerCustomer,omitempty"`
	UsesPerOrderLimit      *int                         `json:"usesPerOrderLimit,omitempty"`
	CombinesWith           *DiscountCombinesWith        `json:"combinesWith,omitempty"`
}

// DiscountAutomaticBasicInput represents input for automatic discount
type DiscountAutomaticBasicInput struct {
	Title                  string                       `json:"title"`
	StartsAt               *time.Time                   `json:"startsAt,omitempty"`
	EndsAt                 *time.Time                   `json:"endsAt,omitempty"`
	CustomerGets           *DiscountCustomerGets        `json:"customerGets"`
	MinimumRequirement     *DiscountMinimumRequirement  `json:"minimumRequirement,omitempty"`
	CombinesWith           *DiscountCombinesWith        `json:"combinesWith,omitempty"`
}

// DiscountCustomerGets represents what the customer gets (the discount)
type DiscountCustomerGets struct {
	Value              *DiscountValue      `json:"value"`
	Items              *DiscountItems      `json:"items"`
	AppliesOnEachItem  *bool               `json:"appliesOnEachItem,omitempty"`
}

// DiscountCustomerBuys represents what the customer must buy (prerequisites)
type DiscountCustomerBuys struct {
	Items    *DiscountItems  `json:"items,omitempty"`
	Quantity *int            `json:"quantity,omitempty"`
	Value    *DiscountAmount `json:"value,omitempty"`
}

// DiscountValue represents the discount value (percentage or fixed amount)
type DiscountValue struct {
	Percentage     *float64         `json:"percentage,omitempty"`
	FixedAmount    *decimal.Decimal `json:"fixedAmount,omitempty"`
}

// DiscountAmount represents a monetary amount
type DiscountAmount struct {
	Amount          *decimal.Decimal `json:"amount"`
	AppliesOnEachItem *bool          `json:"appliesOnEachItem,omitempty"`
}

// DiscountItems represents which items the discount applies to
type DiscountItems struct {
	All           bool     `json:"all,omitempty"`
	ProductIDs    []string `json:"products,omitempty"`
	VariantIDs    []string `json:"variants,omitempty"`
	CollectionIDs []string `json:"collections,omitempty"`
}

// DiscountMinimumRequirement represents minimum purchase requirements
type DiscountMinimumRequirement struct {
	Quantity        *int             `json:"quantity,omitempty"`
	Subtotal        *decimal.Decimal `json:"subtotal,omitempty"`
}

// DiscountCombinesWith represents which discount types this can combine with
type DiscountCombinesWith struct {
	ProductDiscounts  bool `json:"productDiscounts"`
	OrderDiscounts    bool `json:"orderDiscounts"`
	ShippingDiscounts bool `json:"shippingDiscounts"`
}

// GraphQLPagination represents cursor-based pagination info
type GraphQLPagination struct {
	HasNextPage     bool   `json:"hasNextPage"`
	HasPreviousPage bool   `json:"hasPreviousPage"`
	StartCursor     string `json:"startCursor"`
	EndCursor       string `json:"endCursor"`
}

// DiscountUserError represents a user error from GraphQL mutations
type DiscountUserError struct {
	Field   []string `json:"field"`
	Message string   `json:"message"`
	Code    string   `json:"code"`
}

// CodeDiscountNodesListOptions represents options for listing code discount nodes
type CodeDiscountNodesListOptions struct {
	First   *int    `json:"first,omitempty"`
	After   *string `json:"after,omitempty"`
	Last    *int    `json:"last,omitempty"`
	Before  *string `json:"before,omitempty"`
	Query   *string `json:"query,omitempty"`
	Reverse *bool   `json:"reverse,omitempty"`
}

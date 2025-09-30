package goshopify

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/jarcoal/httpmock"
	"github.com/shopspring/decimal"
)

func TestDiscountGraphQLCodeBasicCreate(t *testing.T) {
	setup()
	defer teardown()

	httpmock.RegisterResponder("POST", fmt.Sprintf("https://fooshop.myshopify.com/%s/graphql.json", pathPrefix),
		httpmock.NewBytesResponder(200, loadFixture("discount_code_basic_create.json")))

	percentage := 0.20
	usageLimit := 100
	appliesOnce := true

	input := DiscountCodeBasicInput{
		Title: "Summer Sale",
		Code:  "SUMMER20",
		CustomerGets: &DiscountCustomerGets{
			Value: &DiscountValue{
				Percentage: &percentage,
			},
			Items: &DiscountItems{
				All: true,
			},
		},
		UsageLimit:             &usageLimit,
		AppliesOncePerCustomer: &appliesOnce,
	}

	discount, err := client.DiscountGraphQL.CodeBasicCreate(context.Background(), input)
	if err != nil {
		t.Errorf("DiscountGraphQL.CodeBasicCreate returned error: %v", err)
	}

	expected := &CodeDiscountNode{
		ID:                     "gid://shopify/DiscountCodeNode/1",
		Title:                  "Summer Sale",
		Status:                 DiscountStatusActive,
		AppliesOncePerCustomer: true,
		UsageLimit:             &usageLimit,
	}

	if discount.ID != expected.ID {
		t.Errorf("DiscountGraphQL.CodeBasicCreate returned ID %v, expected %v", discount.ID, expected.ID)
	}

	if discount.Title != expected.Title {
		t.Errorf("DiscountGraphQL.CodeBasicCreate returned Title %v, expected %v", discount.Title, expected.Title)
	}
}

func TestDiscountGraphQLCodeBasicUpdate(t *testing.T) {
	setup()
	defer teardown()

	httpmock.RegisterResponder("POST", fmt.Sprintf("https://fooshop.myshopify.com/%s/graphql.json", pathPrefix),
		httpmock.NewBytesResponder(200, loadFixture("discount_code_basic_update.json")))

	percentage := 0.25
	input := DiscountCodeBasicInput{
		Title: "Summer Sale Updated",
		CustomerGets: &DiscountCustomerGets{
			Value: &DiscountValue{
				Percentage: &percentage,
			},
			Items: &DiscountItems{
				All: true,
			},
		},
	}

	discount, err := client.DiscountGraphQL.CodeBasicUpdate(context.Background(), "gid://shopify/DiscountCodeNode/1", input)
	if err != nil {
		t.Errorf("DiscountGraphQL.CodeBasicUpdate returned error: %v", err)
	}

	if discount.Title != "Summer Sale Updated" {
		t.Errorf("DiscountGraphQL.CodeBasicUpdate returned Title %v, expected %v", discount.Title, "Summer Sale Updated")
	}
}

func TestDiscountGraphQLCodeBxgyCreate(t *testing.T) {
	setup()
	defer teardown()

	httpmock.RegisterResponder("POST", fmt.Sprintf("https://fooshop.myshopify.com/%s/graphql.json", pathPrefix),
		httpmock.NewBytesResponder(200, loadFixture("discount_code_bxgy_create.json")))

	buyQuantity := 2
	getQuantity := 1
	percentage := 1.0
	usesPerOrder := 1

	input := DiscountCodeBxgyInput{
		Title: "Buy 2 Get 1 Free",
		Code:  "BXGY",
		CustomerBuys: &DiscountCustomerBuys{
			Quantity: &buyQuantity,
			Items: &DiscountItems{
				All: true,
			},
		},
		CustomerGets: &DiscountCustomerGets{
			Value: &DiscountValue{
				Percentage: &percentage,
			},
			Items: &DiscountItems{
				All: true,
			},
		},
		UsesPerOrderLimit: &usesPerOrder,
	}

	discount, err := client.DiscountGraphQL.CodeBxgyCreate(context.Background(), input)
	if err != nil {
		t.Errorf("DiscountGraphQL.CodeBxgyCreate returned error: %v", err)
	}

	if discount.Title != "Buy 2 Get 1 Free" {
		t.Errorf("DiscountGraphQL.CodeBxgyCreate returned Title %v, expected %v", discount.Title, "Buy 2 Get 1 Free")
	}
}

func TestDiscountGraphQLAutomaticBasicCreate(t *testing.T) {
	setup()
	defer teardown()

	httpmock.RegisterResponder("POST", fmt.Sprintf("https://fooshop.myshopify.com/%s/graphql.json", pathPrefix),
		httpmock.NewBytesResponder(200, loadFixture("discount_automatic_basic_create.json")))

	fixedAmount := decimal.NewFromFloat(10.0)
	subtotal := decimal.NewFromFloat(50.0)

	input := DiscountAutomaticBasicInput{
		Title: "Automatic 10 Off",
		CustomerGets: &DiscountCustomerGets{
			Value: &DiscountValue{
				FixedAmount: &fixedAmount,
			},
			Items: &DiscountItems{
				All: true,
			},
		},
		MinimumRequirement: &DiscountMinimumRequirement{
			Subtotal: &subtotal,
		},
	}

	discount, err := client.DiscountGraphQL.AutomaticBasicCreate(context.Background(), input)
	if err != nil {
		t.Errorf("DiscountGraphQL.AutomaticBasicCreate returned error: %v", err)
	}

	if discount.Title != "Automatic 10 Off" {
		t.Errorf("DiscountGraphQL.AutomaticBasicCreate returned Title %v, expected %v", discount.Title, "Automatic 10 Off")
	}
}

func TestDiscountGraphQLAutomaticBasicUpdate(t *testing.T) {
	setup()
	defer teardown()

	httpmock.RegisterResponder("POST", fmt.Sprintf("https://fooshop.myshopify.com/%s/graphql.json", pathPrefix),
		httpmock.NewBytesResponder(200, loadFixture("discount_automatic_basic_update.json")))

	fixedAmount := decimal.NewFromFloat(15.0)

	input := DiscountAutomaticBasicInput{
		Title: "Automatic 15 Off",
		CustomerGets: &DiscountCustomerGets{
			Value: &DiscountValue{
				FixedAmount: &fixedAmount,
			},
			Items: &DiscountItems{
				All: true,
			},
		},
	}

	discount, err := client.DiscountGraphQL.AutomaticBasicUpdate(context.Background(), "gid://shopify/DiscountAutomaticNode/1", input)
	if err != nil {
		t.Errorf("DiscountGraphQL.AutomaticBasicUpdate returned error: %v", err)
	}

	if discount.Title != "Automatic 15 Off" {
		t.Errorf("DiscountGraphQL.AutomaticBasicUpdate returned Title %v, expected %v", discount.Title, "Automatic 15 Off")
	}
}

func TestDiscountGraphQLCodeDiscountNodesList(t *testing.T) {
	setup()
	defer teardown()

	httpmock.RegisterResponder("POST", fmt.Sprintf("https://fooshop.myshopify.com/%s/graphql.json", pathPrefix),
		httpmock.NewBytesResponder(200, loadFixture("discount_code_nodes_list.json")))

	first := 10
	opts := CodeDiscountNodesListOptions{
		First: &first,
	}

	discounts, pagination, err := client.DiscountGraphQL.CodeDiscountNodesList(context.Background(), opts)
	if err != nil {
		t.Errorf("DiscountGraphQL.CodeDiscountNodesList returned error: %v", err)
	}

	if len(discounts) != 2 {
		t.Errorf("DiscountGraphQL.CodeDiscountNodesList returned %d discounts, expected 2", len(discounts))
	}

	if pagination == nil {
		t.Error("DiscountGraphQL.CodeDiscountNodesList returned nil pagination")
	}

	if !pagination.HasNextPage {
		t.Error("DiscountGraphQL.CodeDiscountNodesList expected hasNextPage to be true")
	}
}

func TestDiscountGraphQLCodeDiscountNodesGet(t *testing.T) {
	setup()
	defer teardown()

	httpmock.RegisterResponder("POST", fmt.Sprintf("https://fooshop.myshopify.com/%s/graphql.json", pathPrefix),
		httpmock.NewBytesResponder(200, loadFixture("discount_code_node_get.json")))

	discount, err := client.DiscountGraphQL.CodeDiscountNodesGet(context.Background(), "gid://shopify/DiscountCodeNode/1")
	if err != nil {
		t.Errorf("DiscountGraphQL.CodeDiscountNodesGet returned error: %v", err)
	}

	expectedID := "gid://shopify/DiscountCodeNode/1"
	if discount.ID != expectedID {
		t.Errorf("DiscountGraphQL.CodeDiscountNodesGet returned ID %v, expected %v", discount.ID, expectedID)
	}
}

func TestDiscountGraphQLDiscountDelete(t *testing.T) {
	setup()
	defer teardown()

	httpmock.RegisterResponder("POST", fmt.Sprintf("https://fooshop.myshopify.com/%s/graphql.json", pathPrefix),
		httpmock.NewBytesResponder(200, loadFixture("discount_code_delete.json")))

	err := client.DiscountGraphQL.DiscountDelete(context.Background(), "gid://shopify/DiscountCodeNode/1")
	if err != nil {
		t.Errorf("DiscountGraphQL.DiscountDelete returned error: %v", err)
	}
}

func TestDiscountGraphQLCodeBasicCreateWithUserError(t *testing.T) {
	setup()
	defer teardown()

	httpmock.RegisterResponder("POST", fmt.Sprintf("https://fooshop.myshopify.com/%s/graphql.json", pathPrefix),
		httpmock.NewBytesResponder(200, loadFixture("discount_code_create_error.json")))

	percentage := 0.20
	input := DiscountCodeBasicInput{
		Title: "Invalid Discount",
		Code:  "",
		CustomerGets: &DiscountCustomerGets{
			Value: &DiscountValue{
				Percentage: &percentage,
			},
			Items: &DiscountItems{
				All: true,
			},
		},
	}

	_, err := client.DiscountGraphQL.CodeBasicCreate(context.Background(), input)
	if err == nil {
		t.Error("DiscountGraphQL.CodeBasicCreate expected error for invalid input")
	}
}

func TestDiscountValueType(t *testing.T) {
	if DiscountValueTypePercentage != "PERCENTAGE" {
		t.Errorf("DiscountValueTypePercentage = %v, expected PERCENTAGE", DiscountValueTypePercentage)
	}
	if DiscountValueTypeFixedAmount != "FIXED_AMOUNT" {
		t.Errorf("DiscountValueTypeFixedAmount = %v, expected FIXED_AMOUNT", DiscountValueTypeFixedAmount)
	}
}

func TestDiscountStatus(t *testing.T) {
	if DiscountStatusActive != "ACTIVE" {
		t.Errorf("DiscountStatusActive = %v, expected ACTIVE", DiscountStatusActive)
	}
	if DiscountStatusExpired != "EXPIRED" {
		t.Errorf("DiscountStatusExpired = %v, expected EXPIRED", DiscountStatusExpired)
	}
	if DiscountStatusScheduled != "SCHEDULED" {
		t.Errorf("DiscountStatusScheduled = %v, expected SCHEDULED", DiscountStatusScheduled)
	}
}

func TestDiscountCustomerSelection(t *testing.T) {
	if DiscountCustomerSelectionAll != "ALL" {
		t.Errorf("DiscountCustomerSelectionAll = %v, expected ALL", DiscountCustomerSelectionAll)
	}
	if DiscountCustomerSelectionPrerequisite != "PREREQUISITE" {
		t.Errorf("DiscountCustomerSelectionPrerequisite = %v, expected PREREQUISITE", DiscountCustomerSelectionPrerequisite)
	}
}

func TestCodeDiscountNodeStructure(t *testing.T) {
	now := time.Now()
	usageLimit := 100
	totalSales := decimal.NewFromFloat(1000.0)

	node := CodeDiscountNode{
		ID:                     "gid://shopify/DiscountCodeNode/1",
		Title:                  "Test Discount",
		Status:                 DiscountStatusActive,
		CreatedAt:              &now,
		UpdatedAt:              &now,
		AppliesOncePerCustomer: true,
		UsageLimit:             &usageLimit,
		TotalSales:             &totalSales,
	}

	if node.ID == "" {
		t.Error("CodeDiscountNode.ID should not be empty")
	}
	if node.Title != "Test Discount" {
		t.Errorf("CodeDiscountNode.Title = %v, expected Test Discount", node.Title)
	}
	if node.Status != DiscountStatusActive {
		t.Errorf("CodeDiscountNode.Status = %v, expected ACTIVE", node.Status)
	}
}

func TestDiscountInputStructures(t *testing.T) {
	percentage := 0.20
	usageLimit := 100

	input := DiscountCodeBasicInput{
		Title: "Test",
		Code:  "TEST20",
		CustomerGets: &DiscountCustomerGets{
			Value: &DiscountValue{
				Percentage: &percentage,
			},
		},
		UsageLimit: &usageLimit,
	}

	if input.Title != "Test" {
		t.Errorf("DiscountCodeBasicInput.Title = %v, expected Test", input.Title)
	}
	if input.Code != "TEST20" {
		t.Errorf("DiscountCodeBasicInput.Code = %v, expected TEST20", input.Code)
	}
	if *input.CustomerGets.Value.Percentage != 0.20 {
		t.Errorf("DiscountCodeBasicInput.CustomerGets.Value.Percentage = %v, expected 0.20", *input.CustomerGets.Value.Percentage)
	}
}

func TestGraphQLPaginationStructure(t *testing.T) {
	pagination := GraphQLPagination{
		HasNextPage:     true,
		HasPreviousPage: false,
		StartCursor:     "abc123",
		EndCursor:       "xyz789",
	}

	if !pagination.HasNextPage {
		t.Error("GraphQLPagination.HasNextPage should be true")
	}
	if pagination.HasPreviousPage {
		t.Error("GraphQLPagination.HasPreviousPage should be false")
	}
	if pagination.StartCursor != "abc123" {
		t.Errorf("GraphQLPagination.StartCursor = %v, expected abc123", pagination.StartCursor)
	}
}

func TestDiscountUserErrorStructure(t *testing.T) {
	userError := DiscountUserError{
		Field:   []string{"code"},
		Message: "Code is required",
		Code:    "REQUIRED",
	}

	if len(userError.Field) != 1 || userError.Field[0] != "code" {
		t.Errorf("DiscountUserError.Field = %v, expected [code]", userError.Field)
	}
	if userError.Message != "Code is required" {
		t.Errorf("DiscountUserError.Message = %v, expected Code is required", userError.Message)
	}
}

func TestDiscountCombinesWithStructure(t *testing.T) {
	combinesWith := DiscountCombinesWith{
		ProductDiscounts:  true,
		OrderDiscounts:    false,
		ShippingDiscounts: true,
	}

	if !combinesWith.ProductDiscounts {
		t.Error("DiscountCombinesWith.ProductDiscounts should be true")
	}
	if combinesWith.OrderDiscounts {
		t.Error("DiscountCombinesWith.OrderDiscounts should be false")
	}
	if !combinesWith.ShippingDiscounts {
		t.Error("DiscountCombinesWith.ShippingDiscounts should be true")
	}
}

func TestDiscountMinimumRequirementStructure(t *testing.T) {
	quantity := 5
	subtotal := decimal.NewFromFloat(100.0)

	requirement := DiscountMinimumRequirement{
		Quantity: &quantity,
		Subtotal: &subtotal,
	}

	if *requirement.Quantity != 5 {
		t.Errorf("DiscountMinimumRequirement.Quantity = %v, expected 5", *requirement.Quantity)
	}
	if !requirement.Subtotal.Equal(decimal.NewFromFloat(100.0)) {
		t.Errorf("DiscountMinimumRequirement.Subtotal = %v, expected 100.0", requirement.Subtotal)
	}
}

func TestCodeDiscountNodesListOptionsStructure(t *testing.T) {
	first := 10
	query := "status:ACTIVE"
	reverse := true

	opts := CodeDiscountNodesListOptions{
		First:   &first,
		Query:   &query,
		Reverse: &reverse,
	}

	if *opts.First != 10 {
		t.Errorf("CodeDiscountNodesListOptions.First = %v, expected 10", *opts.First)
	}
	if *opts.Query != "status:ACTIVE" {
		t.Errorf("CodeDiscountNodesListOptions.Query = %v, expected status:ACTIVE", *opts.Query)
	}
	if !*opts.Reverse {
		t.Error("CodeDiscountNodesListOptions.Reverse should be true")
	}
}

func TestDiscountItemsStructure(t *testing.T) {
	items := DiscountItems{
		All:           false,
		ProductIDs:    []string{"gid://shopify/Product/1", "gid://shopify/Product/2"},
		VariantIDs:    []string{"gid://shopify/ProductVariant/1"},
		CollectionIDs: []string{"gid://shopify/Collection/1"},
	}

	if items.All {
		t.Error("DiscountItems.All should be false")
	}
	if len(items.ProductIDs) != 2 {
		t.Errorf("DiscountItems.ProductIDs length = %v, expected 2", len(items.ProductIDs))
	}
	if !reflect.DeepEqual(items.ProductIDs, []string{"gid://shopify/Product/1", "gid://shopify/Product/2"}) {
		t.Errorf("DiscountItems.ProductIDs = %v, expected specific product IDs", items.ProductIDs)
	}
}

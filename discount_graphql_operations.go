package goshopify

import (
	"context"
	"fmt"
)

// CodeBasicCreate creates a basic code discount using GraphQL
func (s *DiscountGraphQLServiceOp) CodeBasicCreate(ctx context.Context, input DiscountCodeBasicInput) (*CodeDiscountNode, error) {
	mutation := `
		mutation discountCodeBasicCreate($basicCodeDiscount: DiscountCodeBasicInput!) {
			discountCodeBasicCreate(basicCodeDiscount: $basicCodeDiscount) {
				codeDiscountNode {
					id
					codeDiscount {
						... on DiscountCodeBasic {
							title
							status
							summary
							createdAt
							updatedAt
							startsAt
							endsAt
							appliesOncePerCustomer
							asyncUsageCount
							codesCount
							codes(first: 10) {
								nodes {
									code
								}
							}
							totalSales {
								amount
							}
							customerGets {
								value {
									... on DiscountPercentage {
										percentage
									}
									... on DiscountAmount {
										amount {
											amount
										}
									}
								}
								items {
									... on AllDiscountItems {
										allItems
									}
								}
							}
							minimumRequirement {
								... on DiscountMinimumQuantity {
									greaterThanOrEqualToQuantity
								}
								... on DiscountMinimumSubtotal {
									greaterThanOrEqualToSubtotal {
										amount
									}
								}
							}
							usageLimit
						}
					}
				}
				userErrors {
					field
					message
					code
				}
			}
		}
	`

	vars := map[string]interface{}{
		"basicCodeDiscount": input,
	}

	out := struct {
		DiscountCodeBasicCreate struct {
			CodeDiscountNode *CodeDiscountNode   `json:"codeDiscountNode"`
			UserErrors       []DiscountUserError `json:"userErrors"`
		} `json:"discountCodeBasicCreate"`
	}{}

	err := s.client.GraphQL.Query(ctx, mutation, vars, &out)
	if err != nil {
		return nil, err
	}

	if len(out.DiscountCodeBasicCreate.UserErrors) > 0 {
		return nil, fmt.Errorf("discount creation failed: %s", out.DiscountCodeBasicCreate.UserErrors[0].Message)
	}

	return out.DiscountCodeBasicCreate.CodeDiscountNode, nil
}

// CodeBasicUpdate updates a basic code discount using GraphQL
func (s *DiscountGraphQLServiceOp) CodeBasicUpdate(ctx context.Context, id string, input DiscountCodeBasicInput) (*CodeDiscountNode, error) {
	mutation := `
		mutation discountCodeBasicUpdate($id: ID!, $basicCodeDiscount: DiscountCodeBasicInput!) {
			discountCodeBasicUpdate(id: $id, basicCodeDiscount: $basicCodeDiscount) {
				codeDiscountNode {
					id
					codeDiscount {
						... on DiscountCodeBasic {
							title
							status
							summary
							createdAt
							updatedAt
							startsAt
							endsAt
							appliesOncePerCustomer
							asyncUsageCount
							codesCount
							codes(first: 10) {
								nodes {
									code
								}
							}
							totalSales {
								amount
							}
							usageLimit
						}
					}
				}
				userErrors {
					field
					message
					code
				}
			}
		}
	`

	vars := map[string]interface{}{
		"id":                id,
		"basicCodeDiscount": input,
	}

	out := struct {
		DiscountCodeBasicUpdate struct {
			CodeDiscountNode *CodeDiscountNode   `json:"codeDiscountNode"`
			UserErrors       []DiscountUserError `json:"userErrors"`
		} `json:"discountCodeBasicUpdate"`
	}{}

	err := s.client.GraphQL.Query(ctx, mutation, vars, &out)
	if err != nil {
		return nil, err
	}

	if len(out.DiscountCodeBasicUpdate.UserErrors) > 0 {
		return nil, fmt.Errorf("discount update failed: %s", out.DiscountCodeBasicUpdate.UserErrors[0].Message)
	}

	return out.DiscountCodeBasicUpdate.CodeDiscountNode, nil
}

// CodeBxgyCreate creates a "Buy X Get Y" code discount using GraphQL
func (s *DiscountGraphQLServiceOp) CodeBxgyCreate(ctx context.Context, input DiscountCodeBxgyInput) (*CodeDiscountNode, error) {
	mutation := `
		mutation discountCodeBxgyCreate($bxgyCodeDiscount: DiscountCodeBxgyInput!) {
			discountCodeBxgyCreate(bxgyCodeDiscount: $bxgyCodeDiscount) {
				codeDiscountNode {
					id
					codeDiscount {
						... on DiscountCodeBxgy {
							title
							status
							summary
							createdAt
							updatedAt
							startsAt
							endsAt
							appliesOncePerCustomer
							asyncUsageCount
							codesCount
							codes(first: 10) {
								nodes {
									code
								}
							}
							totalSales {
								amount
							}
							usageLimit
							usesPerOrderLimit
						}
					}
				}
				userErrors {
					field
					message
					code
				}
			}
		}
	`

	vars := map[string]interface{}{
		"bxgyCodeDiscount": input,
	}

	out := struct {
		DiscountCodeBxgyCreate struct {
			CodeDiscountNode *CodeDiscountNode   `json:"codeDiscountNode"`
			UserErrors       []DiscountUserError `json:"userErrors"`
		} `json:"discountCodeBxgyCreate"`
	}{}

	err := s.client.GraphQL.Query(ctx, mutation, vars, &out)
	if err != nil {
		return nil, err
	}

	if len(out.DiscountCodeBxgyCreate.UserErrors) > 0 {
		return nil, fmt.Errorf("BXGY discount creation failed: %s", out.DiscountCodeBxgyCreate.UserErrors[0].Message)
	}

	return out.DiscountCodeBxgyCreate.CodeDiscountNode, nil
}

// AutomaticBasicCreate creates an automatic basic discount using GraphQL
func (s *DiscountGraphQLServiceOp) AutomaticBasicCreate(ctx context.Context, input DiscountAutomaticBasicInput) (*AutomaticDiscountNode, error) {
	mutation := `
		mutation discountAutomaticBasicCreate($automaticBasicDiscount: DiscountAutomaticBasicInput!) {
			discountAutomaticBasicCreate(automaticBasicDiscount: $automaticBasicDiscount) {
				automaticDiscountNode {
					id
					automaticDiscount {
						... on DiscountAutomaticBasic {
							title
							status
							summary
							createdAt
							updatedAt
							startsAt
							endsAt
							asyncUsageCount
							totalSales {
								amount
							}
							customerGets {
								value {
									... on DiscountPercentage {
										percentage
									}
									... on DiscountAmount {
										amount {
											amount
										}
									}
								}
							}
						}
					}
				}
				userErrors {
					field
					message
					code
				}
			}
		}
	`

	vars := map[string]interface{}{
		"automaticBasicDiscount": input,
	}

	out := struct {
		DiscountAutomaticBasicCreate struct {
			AutomaticDiscountNode *AutomaticDiscountNode `json:"automaticDiscountNode"`
			UserErrors            []DiscountUserError    `json:"userErrors"`
		} `json:"discountAutomaticBasicCreate"`
	}{}

	err := s.client.GraphQL.Query(ctx, mutation, vars, &out)
	if err != nil {
		return nil, err
	}

	if len(out.DiscountAutomaticBasicCreate.UserErrors) > 0 {
		return nil, fmt.Errorf("automatic discount creation failed: %s", out.DiscountAutomaticBasicCreate.UserErrors[0].Message)
	}

	return out.DiscountAutomaticBasicCreate.AutomaticDiscountNode, nil
}

// AutomaticBasicUpdate updates an automatic basic discount using GraphQL
func (s *DiscountGraphQLServiceOp) AutomaticBasicUpdate(ctx context.Context, id string, input DiscountAutomaticBasicInput) (*AutomaticDiscountNode, error) {
	mutation := `
		mutation discountAutomaticBasicUpdate($id: ID!, $automaticBasicDiscount: DiscountAutomaticBasicInput!) {
			discountAutomaticBasicUpdate(id: $id, automaticBasicDiscount: $automaticBasicDiscount) {
				automaticDiscountNode {
					id
					automaticDiscount {
						... on DiscountAutomaticBasic {
							title
							status
							summary
							createdAt
							updatedAt
							startsAt
							endsAt
							asyncUsageCount
							totalSales {
								amount
							}
						}
					}
				}
				userErrors {
					field
					message
					code
				}
			}
		}
	`

	vars := map[string]interface{}{
		"id":                     id,
		"automaticBasicDiscount": input,
	}

	out := struct {
		DiscountAutomaticBasicUpdate struct {
			AutomaticDiscountNode *AutomaticDiscountNode `json:"automaticDiscountNode"`
			UserErrors            []DiscountUserError    `json:"userErrors"`
		} `json:"discountAutomaticBasicUpdate"`
	}{}

	err := s.client.GraphQL.Query(ctx, mutation, vars, &out)
	if err != nil {
		return nil, err
	}

	if len(out.DiscountAutomaticBasicUpdate.UserErrors) > 0 {
		return nil, fmt.Errorf("automatic discount update failed: %s", out.DiscountAutomaticBasicUpdate.UserErrors[0].Message)
	}

	return out.DiscountAutomaticBasicUpdate.AutomaticDiscountNode, nil
}

// CodeDiscountNodesList retrieves a list of code discounts with pagination
func (s *DiscountGraphQLServiceOp) CodeDiscountNodesList(ctx context.Context, opts CodeDiscountNodesListOptions) ([]CodeDiscountNode, *GraphQLPagination, error) {
	query := `
		query codeDiscountNodes($first: Int, $after: String, $last: Int, $before: String, $query: String, $reverse: Boolean) {
			codeDiscountNodes(first: $first, after: $after, last: $last, before: $before, query: $query, reverse: $reverse) {
				nodes {
					id
					codeDiscount {
						... on DiscountCodeBasic {
							title
							status
							summary
							createdAt
							updatedAt
							startsAt
							endsAt
							appliesOncePerCustomer
							asyncUsageCount
							codesCount
							codes(first: 10) {
								nodes {
									code
								}
							}
							usageLimit
						}
						... on DiscountCodeBxgy {
							title
							status
							summary
							createdAt
							updatedAt
							startsAt
							endsAt
							appliesOncePerCustomer
							asyncUsageCount
							codesCount
							codes(first: 10) {
								nodes {
									code
								}
							}
							usageLimit
							usesPerOrderLimit
						}
					}
				}
				pageInfo {
					hasNextPage
					hasPreviousPage
					startCursor
					endCursor
				}
			}
		}
	`

	vars := map[string]interface{}{}
	if opts.First != nil {
		vars["first"] = *opts.First
	}
	if opts.After != nil {
		vars["after"] = *opts.After
	}
	if opts.Last != nil {
		vars["last"] = *opts.Last
	}
	if opts.Before != nil {
		vars["before"] = *opts.Before
	}
	if opts.Query != nil {
		vars["query"] = *opts.Query
	}
	if opts.Reverse != nil {
		vars["reverse"] = *opts.Reverse
	}

	out := struct {
		CodeDiscountNodes struct {
			Nodes    []CodeDiscountNode `json:"nodes"`
			PageInfo GraphQLPagination  `json:"pageInfo"`
		} `json:"codeDiscountNodes"`
	}{}

	err := s.client.GraphQL.Query(ctx, query, vars, &out)
	if err != nil {
		return nil, nil, err
	}

	return out.CodeDiscountNodes.Nodes, &out.CodeDiscountNodes.PageInfo, nil
}

// CodeDiscountNodesGet retrieves a single code discount by ID
func (s *DiscountGraphQLServiceOp) CodeDiscountNodesGet(ctx context.Context, id string) (*CodeDiscountNode, error) {
	query := `
		query codeDiscountNode($id: ID!) {
			codeDiscountNode(id: $id) {
				id
				codeDiscount {
					... on DiscountCodeBasic {
						title
						status
						summary
						createdAt
						updatedAt
						startsAt
						endsAt
						appliesOncePerCustomer
						asyncUsageCount
						codesCount
						codes(first: 10) {
							nodes {
								code
							}
						}
						totalSales {
							amount
						}
						customerGets {
							value {
								... on DiscountPercentage {
									percentage
								}
								... on DiscountAmount {
									amount {
										amount
									}
								}
							}
						}
						minimumRequirement {
							... on DiscountMinimumQuantity {
								greaterThanOrEqualToQuantity
							}
							... on DiscountMinimumSubtotal {
								greaterThanOrEqualToSubtotal {
									amount
								}
							}
						}
						usageLimit
					}
					... on DiscountCodeBxgy {
						title
						status
						summary
						createdAt
						updatedAt
						startsAt
						endsAt
						appliesOncePerCustomer
						asyncUsageCount
						codesCount
						codes(first: 10) {
							nodes {
								code
							}
						}
						totalSales {
							amount
						}
						usageLimit
						usesPerOrderLimit
					}
				}
			}
		}
	`

	vars := map[string]interface{}{
		"id": id,
	}

	out := struct {
		CodeDiscountNode *CodeDiscountNode `json:"codeDiscountNode"`
	}{}

	err := s.client.GraphQL.Query(ctx, query, vars, &out)
	if err != nil {
		return nil, err
	}

	if out.CodeDiscountNode == nil {
		return nil, fmt.Errorf("discount not found")
	}

	return out.CodeDiscountNode, nil
}

// DiscountDelete deletes a discount (works for both code and automatic)
func (s *DiscountGraphQLServiceOp) DiscountDelete(ctx context.Context, id string) error {
	mutation := `
		mutation discountCodeDelete($id: ID!) {
			discountCodeDelete(id: $id) {
				deletedCodeDiscountId
				userErrors {
					field
					message
					code
				}
			}
		}
	`

	vars := map[string]interface{}{
		"id": id,
	}

	out := struct {
		DiscountCodeDelete struct {
			DeletedCodeDiscountID string              `json:"deletedCodeDiscountId"`
			UserErrors            []DiscountUserError `json:"userErrors"`
		} `json:"discountCodeDelete"`
	}{}

	err := s.client.GraphQL.Query(ctx, mutation, vars, &out)
	if err != nil {
		return err
	}

	if len(out.DiscountCodeDelete.UserErrors) > 0 {
		return fmt.Errorf("discount deletion failed: %s", out.DiscountCodeDelete.UserErrors[0].Message)
	}

	return nil
}

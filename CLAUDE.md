# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Commands

### Testing
```bash
# Build Docker container and run tests
make && make test

# Run tests directly (via Docker Compose)
docker-compose run --rm test

# Generate coverage report
make coverage
# or manually:
docker-compose run --rm dev sh -c 'go test -coverprofile=coverage.out ./... && go tool cover -html coverage.out -o coverage.html'

# Run specific test
docker-compose run --rm test go test -v -run TestProductList
```

### Building
```bash
# Build Docker test container
make container
# or:
docker-compose build test
```

### Cleanup
```bash
make clean
```

## Architecture

### Client Architecture
The library uses a **service-based architecture** where each Shopify resource (Product, Order, Customer, etc.) is represented by a service accessible through a central `Client` struct.

**Core pattern:**
1. `Client` struct (goshopify.go:58-135) holds HTTP client, app credentials, and rate limit info
2. Each resource has a `Service` interface and `ServiceOp` implementation (e.g., `ProductService` and `ProductServiceOp`)
3. All services are initialized in `NewClient()` and attached to the client struct
4. Services use the client's `Get()`, `Post()`, `Put()`, `Delete()` methods for API calls

**Example flow:**
```go
client := goshopify.NewClient(app, "shop", "token")
products, err := client.Product.List(ctx, options)
// calls ProductServiceOp.List() → client.Get() → client.NewRequest() → HTTP call
```

### Key Components

**goshopify.go** - Core client and HTTP handling
- `Client` struct: Central API client with all services
- `NewRequest()`: Builds authenticated HTTP requests with version and query params
- `Do()`/`doGetHeaders()`: Executes requests with automatic retry on rate limits (429) and 503 errors
- `CheckResponseError()`: Parses Shopify error responses (handles multiple error formats)
- Rate limiting: Tracks via `X-Shopify-Shop-Api-Call-Limit` header, auto-retries with backoff

**options.go** - Client configuration
- `WithVersion(apiVersion)`: Sets Shopify API version (format: "YYYY-MM" or "unstable")
- `WithRetry(n)`: Enables automatic retry on rate limits and 503s
- `WithLogger()`, `WithHTTPClient()`: Custom logging and HTTP client

**Resource files** (e.g., product.go, order.go)
- Service interface defines operations (List, Get, Create, Update, Delete, Count)
- ServiceOp struct implements interface with `client *Client` field
- Resource-specific types and list options
- Some services support `MetafieldsService` for metafield operations

**oauth.go** - OAuth flow helpers
- `App.AuthorizeUrl()`: Generates OAuth authorization URL
- `App.VerifyAuthorizationURL()`: Validates OAuth callback signature
- `App.GetAccessToken()`: Exchanges code for permanent access token

### Authentication
- **OAuth apps**: Use `token` parameter with `NewClient(app, shopName, token)`
- **Private apps**: Use `App.Password` field, pass empty token: `NewClient(app, shopName, "")`

### API Versioning
- Default: Uses oldest stable API ("stable" version)
- Specify version: `NewClient(app, shop, token, goshopify.WithVersion("2024-01"))`
- First API call auto-detects version from `X-Shopify-API-Version` header if using "stable"

### Pagination
- **Legacy**: `ListOptions.Page` and `ListOptions.Limit`
- **Modern**: `ListWithPagination()` returns `Pagination` with `NextPageOptions`/`PreviousPageOptions` containing `PageInfo` token
- Link header format: `<url>; rel="next"` extracted by `extractPagination()`

### Rate Limiting
- Client tracks limits in `RateLimits` field (RequestCount/BucketSize from `X-Shopify-Shop-Api-Call-Limit`)
- Automatic retry: Use `WithRetry(n)` option to retry on 429 errors with `Retry-After` backoff
- Also retries on 503 Service Unavailable

### Testing
- Uses `httpmock` library to mock HTTP responses
- Test files follow `*_test.go` convention
- Common pattern: mock JSON responses, verify struct unmarshaling

## Module Information
- **Module**: `github.com/bold-commerce/go-shopify/v4`
- **Go version**: 1.13+ (tested on 1.21-1.23)
- **Dependencies**:
  - `google/go-querystring`: Query parameter encoding
  - `jarcoal/httpmock`: HTTP mocking for tests
  - `shopspring/decimal`: Decimal number handling

## Discount API Migration (Important)

**Deprecated REST APIs** (as of October 1, 2024):
- `PriceRuleService` - Legacy REST API for discount rules
- `DiscountCodeService` - Legacy REST API for discount codes

**Modern GraphQL API** (Recommended):
- `DiscountGraphQLService` - Use this for all new discount implementations
- Supports code discounts (basic, BXGY) and automatic discounts
- Required scope: `write_discounts`
- Migration guide: https://shopify.dev/docs/apps/build/graphql/migrate

**Example Migration:**

REST (deprecated):
```go
// Old way - still works but deprecated
pr := goshopify.PriceRule{
    Title: "Summer Sale",
    ValueType: "percentage",
    Value: decimal.NewFromFloat(-20),
}
priceRule, _ := client.PriceRule.Create(ctx, pr)
dc := goshopify.PriceRuleDiscountCode{Code: "SUMMER20"}
discountCode, _ := client.DiscountCode.Create(ctx, priceRule.Id, dc)
```

GraphQL (recommended):
```go
// New way - modern GraphQL API
percentage := 0.20
input := goshopify.DiscountCodeBasicInput{
    Title: "Summer Sale",
    Code: "SUMMER20",
    CustomerGets: &goshopify.DiscountCustomerGets{
        Value: &goshopify.DiscountValue{
            Percentage: &percentage,
        },
        Items: &goshopify.DiscountItems{All: true},
    },
}
discount, _ := client.DiscountGraphQL.CodeBasicCreate(ctx, input)
```

GraphQL discount operations:
- `CodeBasicCreate()` - Percentage or fixed amount discounts
- `CodeBxgyCreate()` - Buy X Get Y promotions
- `AutomaticBasicCreate()` - Automatic discounts (no code needed)
- `CodeDiscountNodesList()` - List discounts with pagination
- `DiscountDelete()` - Remove discounts

## Important Notes
- Library uses **v4** module path but maintains backward compatibility with v2/v3 import paths
- Not all Shopify resources implemented - use `Client.Get()`, `Post()`, `Put()`, `Delete()` for custom endpoints
- Tests run in Docker to ensure consistent Go environment
- Service implementations are in flat file structure (no subdirectories per resource)
- **Use GraphQL for discounts** - REST discount APIs are deprecated but still functional
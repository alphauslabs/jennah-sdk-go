package jennah

import (
	"context"

	gatewayv1 "github.com/alphauslabs/jennah-sdk-go/jennah/gateway/v1"
)

// GatewayAPI manages enterprise LLM and MCP governance policies, token and USD
// budgets, and audit/usage telemetry for deployments running agentgateway.
type GatewayAPI struct{ c *Client }

// Status reports whether gateway governance and OTLP ingestion are enabled,
// along with operator-level defaults and read-only guardrails.
func (g GatewayAPI) Status(ctx context.Context) (*gatewayv1.GetGatewayStatusResponse, error) {
	return g.c.gateway.GetGatewayStatus(ctx, &gatewayv1.GetGatewayStatusRequest{})
}

// ListPolicies returns the enterprise's ordered gateway policies alongside any
// read-only operator-enforced static guardrails.
func (g GatewayAPI) ListPolicies(ctx context.Context) (*gatewayv1.ListGatewayPoliciesResponse, error) {
	return g.c.gateway.ListGatewayPolicies(ctx, &gatewayv1.ListGatewayPoliciesRequest{})
}

// UpsertPolicy creates or replaces one enterprise gateway policy.
func (g GatewayAPI) UpsertPolicy(ctx context.Context, in *gatewayv1.UpsertGatewayPolicyRequest) (*gatewayv1.UpsertGatewayPolicyResponse, error) {
	return g.c.gateway.UpsertGatewayPolicy(ctx, in)
}

// DeletePolicy deletes one enterprise gateway policy by policy_id.
func (g GatewayAPI) DeletePolicy(ctx context.Context, policyID string) (*gatewayv1.DeleteGatewayPolicyResponse, error) {
	return g.c.gateway.DeleteGatewayPolicy(ctx, &gatewayv1.DeleteGatewayPolicyRequest{PolicyId: policyID})
}

// ListBudgets returns the enterprise's token and USD budgets with current UTC
// window consumption.
func (g GatewayAPI) ListBudgets(ctx context.Context) (*gatewayv1.ListGatewayBudgetsResponse, error) {
	return g.c.gateway.ListGatewayBudgets(ctx, &gatewayv1.ListGatewayBudgetsRequest{})
}

// UpsertBudget creates or replaces one enterprise or API-key budget.
func (g GatewayAPI) UpsertBudget(ctx context.Context, in *gatewayv1.UpsertGatewayBudgetRequest) (*gatewayv1.UpsertGatewayBudgetResponse, error) {
	return g.c.gateway.UpsertGatewayBudget(ctx, in)
}

// DeleteBudget deletes one gateway budget by budget_id.
func (g GatewayAPI) DeleteBudget(ctx context.Context, budgetID string) (*gatewayv1.DeleteGatewayBudgetResponse, error) {
	return g.c.gateway.DeleteGatewayBudget(ctx, &gatewayv1.DeleteGatewayBudgetRequest{BudgetId: budgetID})
}

// ListEvents lists governed gateway audit events newest first.
func (g GatewayAPI) ListEvents(ctx context.Context, in *gatewayv1.ListGatewayEventsRequest) (*gatewayv1.ListGatewayEventsResponse, error) {
	if in == nil {
		in = &gatewayv1.ListGatewayEventsRequest{}
	}
	return g.c.gateway.ListGatewayEvents(ctx, in)
}

// Usage returns aggregated gateway request, token, and micro-USD spend totals
// over a time window.
func (g GatewayAPI) Usage(ctx context.Context, in *gatewayv1.GetGatewayUsageRequest) (*gatewayv1.GetGatewayUsageResponse, error) {
	if in == nil {
		in = &gatewayv1.GetGatewayUsageRequest{}
	}
	return g.c.gateway.GetGatewayUsage(ctx, in)
}

// CreateToken mints a new enterprise-scoped remote gateway token (`jennah_gw_`).
func (g GatewayAPI) CreateToken(ctx context.Context, name string) (*gatewayv1.CreateGatewayTokenResponse, error) {
	return g.c.gateway.CreateGatewayToken(ctx, &gatewayv1.CreateGatewayTokenRequest{Name: name})
}

// ListTokens lists remote gateway token metadata (never raw secrets).
func (g GatewayAPI) ListTokens(ctx context.Context, includeRevoked bool) (*gatewayv1.ListGatewayTokensResponse, error) {
	return g.c.gateway.ListGatewayTokens(ctx, &gatewayv1.ListGatewayTokensRequest{IncludeRevoked: includeRevoked})
}

// RevokeToken revokes one remote gateway token by token_id.
func (g GatewayAPI) RevokeToken(ctx context.Context, tokenID string) (*gatewayv1.RevokeGatewayTokenResponse, error) {
	return g.c.gateway.RevokeGatewayToken(ctx, &gatewayv1.RevokeGatewayTokenRequest{TokenId: tokenID})
}

// ListPrices lists the enterprise's own model prices, with their newest changes
// when includeHistory is true. Server prices are not listed; see ResolvePrice.
func (g GatewayAPI) ListPrices(ctx context.Context, includeHistory bool) (*gatewayv1.ListGatewayPricesResponse, error) {
	return g.c.gateway.ListGatewayPrices(ctx, &gatewayv1.ListGatewayPricesRequest{IncludeHistory: includeHistory})
}

// SetPrice creates or replaces the enterprise's price for one model name or '*'
// pattern. Input and output rates are required; zero means free.
func (g GatewayAPI) SetPrice(ctx context.Context, pattern string, terms *gatewayv1.GatewayPriceTerms) (*gatewayv1.SetGatewayPriceResponse, error) {
	return g.c.gateway.SetGatewayPrice(ctx, &gatewayv1.SetGatewayPriceRequest{Pattern: pattern, Terms: terms})
}

// DeletePrice deletes the enterprise's price for one model name or pattern.
func (g GatewayAPI) DeletePrice(ctx context.Context, pattern string) (*gatewayv1.DeleteGatewayPriceResponse, error) {
	return g.c.gateway.DeleteGatewayPrice(ctx, &gatewayv1.DeleteGatewayPriceRequest{Pattern: pattern})
}

// ResolvePrice returns the price one model gets, and where it comes from.
func (g GatewayAPI) ResolvePrice(ctx context.Context, model string) (*gatewayv1.ResolveGatewayPriceResponse, error) {
	return g.c.gateway.ResolveGatewayPrice(ctx, &gatewayv1.ResolveGatewayPriceRequest{Model: model})
}

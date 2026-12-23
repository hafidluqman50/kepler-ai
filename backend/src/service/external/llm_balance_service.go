package external

// Owns: reading what is left at a provider that shares it: Command Code, DeepSeek, OpenRouter.
// Does not own: whose key it is (service/llmprofile), token usage of a chat (service/chat).

import (
    "context"
    "encoding/json"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/config"
    "io"
    "log/slog"
    "net/http"
    "net/url"
    "strconv"
    "strings"
    "time"
)

const balanceTimeout = 15 * time.Second

type LLMBalanceWindow struct {
    Name string `json:"name"`
    Used float64 `json:"used"`
    Limit float64 `json:"limit"`
    ResetsAt *time.Time `json:"resets_at"`
}

type LLMBalance struct {
    Supported bool `json:"supported"`
    Plan string `json:"plan"`
    Currency string `json:"currency"`
    Remaining *float64 `json:"remaining"`
    Spent *float64 `json:"spent"`
    RenewsAt *time.Time `json:"renews_at"`
    Windows []LLMBalanceWindow `json:"windows"`
}

func (service *LLMService) Balance(ctx context.Context, connection LLMConnection) (LLMBalance, error) {
    return FetchBalance(ctx, config.NewSafeHTTPClient(service.AllowPrivate, balanceTimeout), connection)
}

func FetchBalance(ctx context.Context, client *http.Client, connection LLMConnection) (LLMBalance, error) {
    address, err := url.Parse(connection.BaseURL)
    if err != nil || address.Scheme != "https" || connection.APIKey == "" {
        return LLMBalance{}, nil
    }

    switch strings.ToLower(address.Host) {
    case "api.commandcode.ai":
        return commandCodeBalance(ctx, client, connection.APIKey)
    case "api.deepseek.com":
        return deepSeekBalance(ctx, client, connection.APIKey)
    case "openrouter.ai":
        return openRouterBalance(ctx, client, connection.APIKey)
    default:
        return LLMBalance{}, nil
    }
}

type commandCodeWindow struct {
    Used *float64 `json:"used"`
    Cap float64 `json:"cap"`
    ResetAt int64 `json:"resetAt"`
}

func commandCodeBalance(ctx context.Context, client *http.Client, key string) (LLMBalance, error) {
    const origin = "https://api.commandcode.ai/alpha"
    var account struct {
        Org *struct {
            ID string `json:"id"`
        } `json:"org"`
    }

    if err := getBalance(ctx, client, origin+"/whoami", key, &account); err != nil {
        return LLMBalance{}, err
    }

    query := ""
    if account.Org != nil && account.Org.ID != "" {
        query = "?" + url.Values{"orgId": {account.Org.ID}}.Encode()
    }

    var billing struct {
        Credits struct {
            Monthly *float64 `json:"monthlyCredits"`
            Purchased *float64 `json:"purchasedCredits"`
            Free *float64 `json:"freeCredits"`
        } `json:"credits"`
        WindowLimits struct {
            FiveHour *commandCodeWindow `json:"fiveHour"`
            Weekly *commandCodeWindow `json:"weekly"`
        } `json:"windowLimits"`
    }

    if err := getBalance(ctx, client, origin+"/billing/credits"+query, key, &billing); err != nil {
        return LLMBalance{}, err
    }

    balance := LLMBalance{Supported: true, Currency: "USD"}
    for _, part := range []*float64{billing.Credits.Monthly, billing.Credits.Purchased, billing.Credits.Free} {
        if part == nil {
            continue
        }

        if balance.Remaining == nil {
            balance.Remaining = new(float64)
        }

        *balance.Remaining += *part
    }

    for _, window := range []struct {
        name string
        limit *commandCodeWindow
    }{{"5-hour", billing.WindowLimits.FiveHour}, {"Weekly", billing.WindowLimits.Weekly}} {
        if window.limit == nil || window.limit.Used == nil || window.limit.Cap <= 0 {
            continue
        }

        entry := LLMBalanceWindow{Name: window.name, Used: *window.limit.Used, Limit: window.limit.Cap}
        if window.limit.ResetAt > 0 {
            resetsAt := time.UnixMilli(window.limit.ResetAt).UTC()
            entry.ResetsAt = &resetsAt
        }

        balance.Windows = append(balance.Windows, entry)
    }

    if balance.Remaining == nil && len(balance.Windows) == 0 {
        return LLMBalance{}, fmt.Errorf("llm: command code balance has no known fields")
    }

    var subscription struct {
        Data *struct {
            PlanID string `json:"planId"`
            CurrentPeriodStart string `json:"currentPeriodStart"`
            CurrentPeriodEnd *time.Time `json:"currentPeriodEnd"`
        } `json:"data"`
    }

    if err := getBalance(ctx, client, origin+"/billing/subscriptions"+query, key, &subscription); err != nil || subscription.Data == nil {
        slog.WarnContext(ctx, "llm: command code plan unavailable", "error", err)
        return balance, nil
    }

    balance.Plan = strings.TrimSuffix(strings.TrimPrefix(subscription.Data.PlanID, "individual-"), "-v1")
    balance.RenewsAt = subscription.Data.CurrentPeriodEnd
    if subscription.Data.CurrentPeriodStart == "" || balance.Remaining == nil {
        return balance, nil
    }

    period := url.Values{"since": {subscription.Data.CurrentPeriodStart}}
    if account.Org != nil && account.Org.ID != "" {
        period.Set("orgId", account.Org.ID)
    }

    var summary struct {
        TotalCost *float64 `json:"totalCost"`
    }

    if err := getBalance(ctx, client, origin+"/usage/summary?"+period.Encode(), key, &summary); err != nil || summary.TotalCost == nil {
        slog.WarnContext(ctx, "llm: command code monthly use unavailable", "error", err)
        return balance, nil
    }

    if total := *summary.TotalCost + *balance.Remaining; total > 0 {
        balance.Windows = append(balance.Windows, LLMBalanceWindow{Name: "Monthly", Used: *summary.TotalCost, Limit: total, ResetsAt: balance.RenewsAt})
    }

    return balance, nil
}

func deepSeekBalance(ctx context.Context, client *http.Client, key string) (LLMBalance, error) {
    var body struct {
        Infos []struct {
            Currency string `json:"currency"`
            Total string `json:"total_balance"`
        } `json:"balance_infos"`
    }

    if err := getBalance(ctx, client, "https://api.deepseek.com/user/balance", key, &body); err != nil {
        return LLMBalance{}, err
    }

    balance := LLMBalance{Supported: true}
    for _, info := range body.Infos {
        total, err := strconv.ParseFloat(info.Total, 64)
        if err != nil {
            return LLMBalance{}, fmt.Errorf("llm: decode deepseek balance: %w", err)
        }

        if balance.Remaining == nil || *balance.Remaining == 0 {
            balance.Remaining, balance.Currency = &total, info.Currency
        }
    }

    if balance.Remaining == nil {
        return LLMBalance{}, fmt.Errorf("llm: deepseek balance is empty")
    }

    return balance, nil
}

func openRouterBalance(ctx context.Context, client *http.Client, key string) (LLMBalance, error) {
    var body struct {
        Data struct {
            Remaining *float64 `json:"limit_remaining"`
            Usage *float64 `json:"usage"`
        } `json:"data"`
    }

    if err := getBalance(ctx, client, "https://openrouter.ai/api/v1/key", key, &body); err != nil {
        return LLMBalance{}, err
    }

    return LLMBalance{Supported: true, Currency: "USD", Remaining: body.Data.Remaining, Spent: body.Data.Usage}, nil
}

func getBalance(ctx context.Context, client *http.Client, address, key string, output any) error {
    request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
    if err != nil {
        return err
    }

    request.Header.Set("Authorization", "Bearer "+key)
    response, err := client.Do(request)
    if err != nil {
        return fmt.Errorf("llm: get balance: %w", err)
    }

    defer response.Body.Close()
    if response.StatusCode >= 300 {
        raw, _ := io.ReadAll(io.LimitReader(response.Body, 2048))
        return &UpstreamError{Status: response.StatusCode, Detail: errorDetail(raw)}
    }

    if err := json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(output); err != nil {
        return fmt.Errorf("llm: decode balance: %w", err)
    }

    return nil
}

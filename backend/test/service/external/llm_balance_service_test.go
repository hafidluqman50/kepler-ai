package external_test

import (
    "context"
    "errors"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "io"
    "net/http"
    "strings"
    "testing"
    "time"
)

type cannedTransport struct {
    t *testing.T
    answers map[string]string
    asked []string
}

func (transport *cannedTransport) RoundTrip(request *http.Request) (*http.Response, error) {
    if request.Header.Get("Authorization") != "Bearer sk-test" {
        transport.t.Errorf("expected the bearer key, got %q", request.Header.Get("Authorization"))
    }

    transport.asked = append(transport.asked, request.URL.String())
    status, body := http.StatusOK, transport.answers[request.URL.String()]
    if body == "" {
        status, body = http.StatusUnauthorized, `{"error":{"message":"invalid key"}}`
    }

    return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
}

func fetchBalance(t *testing.T, baseURL string, answers map[string]string) (external.LLMBalance, []string, error) {
    t.Helper()
    transport := &cannedTransport{t: t, answers: answers}
    balance, err := external.FetchBalance(context.Background(), &http.Client{Transport: transport}, external.LLMConnection{BaseURL: baseURL, APIKey: "sk-test"})
    return balance, transport.asked, err
}

func TestFetchBalance_CommandCode(t *testing.T) {
    credits := `{"credits":{"monthlyCredits":60.5,"purchasedCredits":2.5,"freeCredits":0},"windowLimits":{"limited":true,"fiveHour":{"used":4.1,"cap":22,"resetAt":1798038000000},"weekly":{"used":9,"cap":55}}}`
    balance, _, err := fetchBalance(t, "https://api.commandcode.ai/provider/v1", map[string]string{
        "https://api.commandcode.ai/alpha/whoami": `{"user":{"userName":"luqman"},"org":null}`,
        "https://api.commandcode.ai/alpha/billing/credits": credits,
        "https://api.commandcode.ai/alpha/billing/subscriptions": `{"data":{"planId":"individual-pro-v1","status":"active","currentPeriodStart":"2026-12-14T00:00:00.000Z","currentPeriodEnd":"2027-01-14T00:00:00.000Z"}}`,
        "https://api.commandcode.ai/alpha/usage/summary?since=2026-12-14T00%3A00%3A00.000Z": `{"totalCost":17}`,
    })
    if err != nil || !balance.Supported || balance.Remaining == nil || *balance.Remaining != 63 || balance.Plan != "pro" || balance.RenewsAt == nil || balance.RenewsAt.Day() != 14 {
        t.Fatalf("expected 63 left on pro, got %+v (%v)", balance, err)
    }

    if len(balance.Windows) != 3 || balance.Windows[0].Limit != 22 || !balance.Windows[0].ResetsAt.Equal(time.UnixMilli(1798038000000)) || balance.Windows[1].ResetsAt != nil {
        t.Fatalf("expected three windows, got %+v", balance.Windows)
    }

    if monthly := balance.Windows[2]; monthly.Name != "Monthly" || monthly.Used != 17 || monthly.Limit != 80 || !monthly.ResetsAt.Equal(*balance.RenewsAt) {
        t.Fatalf("expected 17 of 80 until the renewal, got %+v", monthly)
    }

    balance, asked, err := fetchBalance(t, "https://api.commandcode.ai/provider/v1", map[string]string{
        "https://api.commandcode.ai/alpha/whoami": `{"user":{},"org":{"id":"org_1"}}`,
        "https://api.commandcode.ai/alpha/billing/credits?orgId=org_1": credits,
    })
    if err != nil || balance.Plan != "" || balance.Remaining == nil || len(asked) != 3 {
        t.Fatalf("expected the organization's credits without a plan, got %+v %v (%v)", balance, asked, err)
    }
}

func TestFetchBalance_CommandCodeUnknownShapeIsAnError(t *testing.T) {
    _, _, err := fetchBalance(t, "https://api.commandcode.ai/provider/v1", map[string]string{
        "https://api.commandcode.ai/alpha/whoami": `{"user":{}}`,
        "https://api.commandcode.ai/alpha/billing/credits": `{"changed":true}`,
    })
    if err == nil {
        t.Fatal("expected an error, not a zero balance")
    }
}

func TestFetchBalance_DeepSeekAndOpenRouter(t *testing.T) {
    balance, _, err := fetchBalance(t, "https://api.deepseek.com/v1", map[string]string{
        "https://api.deepseek.com/user/balance": `{"is_available":true,"balance_infos":[{"currency":"CNY","total_balance":"0.00"},{"currency":"USD","total_balance":"7.25"}]}`,
    })
    if err != nil || balance.Remaining == nil || *balance.Remaining != 7.25 || balance.Currency != "USD" {
        t.Fatalf("expected 7.25 USD, got %+v (%v)", balance, err)
    }

    balance, _, err = fetchBalance(t, "https://openrouter.ai/api/v1", map[string]string{
        "https://openrouter.ai/api/v1/key": `{"data":{"limit":null,"limit_remaining":null,"usage":3.5}}`,
    })
    if err != nil || balance.Remaining != nil || balance.Spent == nil || *balance.Spent != 3.5 {
        t.Fatalf("expected spend without a limit, got %+v (%v)", balance, err)
    }
}

func TestFetchBalance_RefusedKeyAndOtherHosts(t *testing.T) {
    var upstream *external.UpstreamError
    if _, _, err := fetchBalance(t, "https://api.deepseek.com", nil); !errors.As(err, &upstream) || upstream.Status != http.StatusUnauthorized {
        t.Fatalf("expected the provider's 401, got %v", err)
    }

    for _, address := range []string{"https://api.commandcode.ai.evil.test/v1", "https://api.example.com/v1", "http://api.deepseek.com", "https://api.deepseek.com:8443"} {
        balance, asked, err := fetchBalance(t, address, nil)
        if err != nil || balance.Supported || len(asked) != 0 {
            t.Fatalf("expected no request for %s, got %+v %v (%v)", address, balance, asked, err)
        }
    }
}

func TestFetchBalance_CommandCodeWithoutAUsageSummaryKeepsTheRest(t *testing.T) {
    balance, _, err := fetchBalance(t, "https://api.commandcode.ai/provider/v1", map[string]string{
        "https://api.commandcode.ai/alpha/whoami": `{"user":{}}`,
        "https://api.commandcode.ai/alpha/billing/credits": `{"credits":{"monthlyCredits":22.71}}`,
        "https://api.commandcode.ai/alpha/billing/subscriptions": `{"data":{"planId":"individual-goat","currentPeriodStart":"2026-12-14T00:00:00.000Z"}}`,
    })
    if err != nil || balance.Plan != "goat" || *balance.Remaining != 22.71 || len(balance.Windows) != 0 {
        t.Fatalf("expected the balance without a monthly bar, got %+v (%v)", balance, err)
    }
}

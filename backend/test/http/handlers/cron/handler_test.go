package cronhandler_test

import (
    cronhandler "github.com/hafidluqman50/keplerai-backend/src/http/handlers/cron"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
)

func TestNudges_RefusesCallsWithoutTheSecret(t *testing.T) {
    gin.SetMode(gin.TestMode)
    router := gin.New()
    router.GET("/nudges", cronhandler.Nudges)
    for name, test := range map[string]struct{ secret, header string }{
        "no header": {"right", ""},
        "wrong secret": {"right", "Bearer wrong"},
        "secret not configured": {"", "Bearer "},
    } {
        t.Run(name, func(t *testing.T) {
            cronhandler.Configure(nil, test.secret)
            request := httptest.NewRequest(http.MethodGet, "/nudges", nil)
            request.Header.Set("Authorization", test.header)
            recorder := httptest.NewRecorder()
            router.ServeHTTP(recorder, request)
            if recorder.Code != http.StatusUnauthorized {
                t.Fatalf("expected 401, got %d", recorder.Code)
            }
        })
    }
}

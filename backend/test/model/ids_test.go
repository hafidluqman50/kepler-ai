package model_test

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "testing"
)

func TestValidUUID_AcceptsOnlyCanonicalUUIDs(t *testing.T) {
    for _, ok := range []string{"3f2c1a9e-6b7d-4c1e-9a2b-0d4e5f6a7b8c", "3F2C1A9E-6B7D-4C1E-9A2B-0D4E5F6A7B8C"} {
        if !model.ValidUUID(ok) {
            t.Errorf("expected %q valid, got invalid", ok)
        }
    }

    for _, bad := range []string{"", "1", "3f2c1a9e6b7d4c1e9a2b0d4e5f6a7b8c", "3f2c1a9e-6b7d-4c1e-9a2b-0d4e5f6a7b8g", "3f2c1a9e-6b7d-4c1e-9a2b_0d4e5f6a7b8c", "' OR 1=1 --                         "} {
        if model.ValidUUID(bad) {
            t.Errorf("expected %q invalid, got valid", bad)
        }
    }
}

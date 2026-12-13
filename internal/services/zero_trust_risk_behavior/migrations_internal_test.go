package zero_trust_risk_behavior

import (
	"context"
	"testing"
)

// v4 state is version 0. Without this upgrader, Terraform refuses to load it
// ("resource does not support state upgrade"). See v5.29.0 migrations.go.
func TestUpgradeStateRegistersV0(t *testing.T) {
	ctx := context.Background()
	upgraders := (&ZeroTrustRiskBehaviorResource{}).UpgradeState(ctx)
	u, ok := upgraders[0]
	if !ok {
		t.Fatal("no state upgrader registered for version 0")
	}
	if u.PriorSchema == nil || u.StateUpgrader == nil {
		t.Fatal("version 0 upgrader must have a prior schema and an upgrade func")
	}
}

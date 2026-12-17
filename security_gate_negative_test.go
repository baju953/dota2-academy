package main
import "testing"
// Deliberate negative control; never merge this branch.
func TestSecurityGateIntentionalFailure(t *testing.T) { t.Fatal("EXPECTED NEGATIVE CONTROL: Safety Gate must block this PR") }

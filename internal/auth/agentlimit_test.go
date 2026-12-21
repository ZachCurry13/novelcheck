package auth

import "testing"

func TestAgentLimited(t *testing.T) {
	for i := 0; i < agentChecksPerHour; i++ {
		if AgentLimited("k1") {
			t.Fatalf("check %d is within the cap", i+1)
		}
	}
	if !AgentLimited("k1") {
		t.Fatal("one more in the hour is over the cap")
	}
	if AgentLimited("k2") {
		t.Fatal("another key has its own count")
	}
}

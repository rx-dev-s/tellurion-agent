package aistore

import "testing"

// 终态与 failure_class 必须一致：completed 只能是 none，失败不得写 completed。
func TestValidateExploreRunTerminal(t *testing.T) {
	valid := []struct {
		status, class string
	}{
		{ExploreRunStatusCompleted, ExploreRunFailureNone},
		{ExploreRunStatusFailed, ExploreRunFailureEnvironment},
		{ExploreRunStatusFailed, ExploreRunFailureCommitteeRejected},
		{ExploreRunStatusFailed, ExploreRunFailureRunFailed},
		{ExploreRunStatusFailed, ExploreRunFailureAdmissionNotConvened},
		{ExploreRunStatusCancelled, ExploreRunFailureCancelled},
		{ExploreRunStatusInterrupted, ExploreRunFailureInterrupted},
	}
	for _, tc := range valid {
		if err := validateExploreRunTerminal(tc.status, tc.class); err != nil {
			t.Errorf("%s/%s 应合法: %v", tc.status, tc.class, err)
		}
	}

	invalid := []struct {
		status, class string
	}{
		{ExploreRunStatusCompleted, ExploreRunFailureEnvironment},
		{ExploreRunStatusCompleted, ""},
		{ExploreRunStatusFailed, ExploreRunFailureNone},
		{ExploreRunStatusFailed, ""},
		{ExploreRunStatusCancelled, ExploreRunFailureRunFailed},
		{ExploreRunStatusInterrupted, ExploreRunFailureNone},
		{ExploreRunStatusRunning, ExploreRunFailureNone},
	}
	for _, tc := range invalid {
		if err := validateExploreRunTerminal(tc.status, tc.class); err == nil {
			t.Errorf("%s/%s 应被拒绝", tc.status, tc.class)
		}
	}
}

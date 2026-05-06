package entities

import "testing"

func TestOKRCycle_CanSubmitCheckin(t *testing.T) {
	cases := []struct {
		status string
		want   bool
	}{
		{CycleStatusActive, true},
		{CycleStatusDraft, false},
		{CycleStatusReviewing, false},
		{CycleStatusClosed, false},
		{CycleStatusCancelled, false},
	}
	for _, tc := range cases {
		c := &OKRCycle{Status: tc.status}
		if got := c.CanSubmitCheckin(); got != tc.want {
			t.Errorf("CanSubmitCheckin() for status=%s: got %v, want %v", tc.status, got, tc.want)
		}
	}
}

func TestOKRCycle_CanEditOKR(t *testing.T) {
	cases := []struct {
		status string
		want   bool
	}{
		{CycleStatusDraft, true},
		{CycleStatusActive, true},
		{CycleStatusReviewing, false},
		{CycleStatusClosed, false},
		{CycleStatusCancelled, false},
	}
	for _, tc := range cases {
		c := &OKRCycle{Status: tc.status}
		if got := c.CanEditOKR(); got != tc.want {
			t.Errorf("CanEditOKR() for status=%s: got %v, want %v", tc.status, got, tc.want)
		}
	}
}

func TestOKRCycle_CanDeleteOKR(t *testing.T) {
	cases := []struct {
		status string
		want   bool
	}{
		{CycleStatusDraft, true},
		{CycleStatusActive, true},
		{CycleStatusReviewing, false},
		{CycleStatusClosed, false},
		{CycleStatusCancelled, false},
	}
	for _, tc := range cases {
		c := &OKRCycle{Status: tc.status}
		if got := c.CanDeleteOKR(); got != tc.want {
			t.Errorf("CanDeleteOKR() for status=%s: got %v, want %v", tc.status, got, tc.want)
		}
	}
}

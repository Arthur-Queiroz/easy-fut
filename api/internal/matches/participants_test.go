package matches

import (
	"errors"
	"testing"
)

func TestCheckParticipantsEditable(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   error
	}{
		{"aberta permite", "open", nil},
		{"fechada permite", "closed", nil},
		{"times sorteados permite", "teams_drawn", nil},
		{"em votacao permite", "voting", nil},
		{"finalizada bloqueia", "finished", ErrParticipantsLocked},
		{"cancelada bloqueia", "cancelled", ErrParticipantsLocked},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := CheckParticipantsEditable(tc.status); !errors.Is(err, tc.want) {
				t.Fatalf("CheckParticipantsEditable(%q) = %v; esperado %v", tc.status, err, tc.want)
			}
		})
	}
}
